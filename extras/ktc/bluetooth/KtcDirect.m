#import <AppKit/AppKit.h>
#import <IOBluetooth/IOBluetooth.h>
#import <CommonCrypto/CommonHMAC.h>
#import <Network/Network.h>
#import <Security/Security.h>
#import <arpa/inet.h>
#import <sys/socket.h>
#import <netinet/tcp.h>
#import <sys/stat.h>
#import <fcntl.h>
#import <unistd.h>

static NSString *baseDir;
static double now(void) { return NSProcessInfo.processInfo.systemUptime; }
static NSString *file(NSString *name) { return [baseDir stringByAppendingPathComponent:name]; }
static BOOL flag(NSString *name) {return [NSFileManager.defaultManager fileExistsAtPath:file(name)];}
static void record(NSString *s) {
    NSString *path=file(@"direct.log");
    if ([NSFileManager.defaultManager attributesOfItemAtPath:path error:NULL].fileSize > 256*1024)
        [@"" writeToFile:path atomically:YES encoding:NSUTF8StringEncoding error:NULL];
    FILE *f=fopen(path.fileSystemRepresentation,"a");
    if(f){fprintf(f,"%s %s\n",NSDate.date.description.UTF8String,s.UTF8String);fclose(f);}
}
static NSArray *lines(NSString *name) {
    return [[NSString stringWithContentsOfFile:file(name) encoding:NSUTF8StringEncoding error:NULL] componentsSeparatedByCharactersInSet:NSCharacterSet.newlineCharacterSet];
}
static NSData *bytes(const void *p,NSUInteger n){return [NSData dataWithBytes:p length:n];}
static NSData *octet(uint8_t x){return bytes(&x,1);}
static NSData *tag(NSData *key, uint8_t direction, NSData *pair) {
    uint8_t magic[3]={0x52,0x46,direction},digest[32];
    NSMutableData *message=[bytes(magic,3) mutableCopy];
    [message appendData:pair];
    CCHmac(kCCHmacAlgSHA256,key.bytes,key.length,message.bytes,message.length,digest);
    return bytes(digest,sizeof digest);
}
static BOOL matches(NSData *a,NSData *b) {
    if(a.length!=b.length)return NO;
    uint8_t v=0;
    for(NSUInteger i=0;i<a.length;i++)v |= ((const uint8_t*)a.bytes)[i]^((const uint8_t*)b.bytes)[i];
    return v==0;
}

typedef NS_ENUM(int, State) { Disconnected, Connecting, Hello, Proof, Echo, Burst, Idle, Starting, Streaming };

@interface KtcDirect : NSObject <NSApplicationDelegate, IOBluetoothRFCOMMChannelDelegate>
@end
@implementation KtcDirect {
    IOBluetoothDevice *_device;
    IOBluetoothRFCOMMChannel *_channel;
    BluetoothRFCOMMChannelID _number;
    NSMutableData *_rx;
    NSMutableDictionary<NSNumber*,NSData*> *_inflight;
    NSUInteger _ticket;
    NSData *_key, *_proof, *_challenge;
    NSMutableArray<NSNumber*> *_rtt;
    State _state;
    double _started,_last,_sent,_retryAt,_burstBegin;
    BOOL _tested,_closing;
    int _samples;
    int _burstCount,_tries;
    NSStatusItem *_item;
    NSMenuItem *_label;
    NSMenuItem *_measurement;
    nw_listener_t _listener;
    nw_connection_t _socket;
    id _activity;
}

- (void)status:(NSString*)message {
    record(message);
    _item.button.toolTip = message;
    _label.title=message;
}

- (void)applicationDidFinishLaunching:(NSNotification*)n {
    record(@"KTC Direct started");
    // A full RTT + bandwidth sweep is now an explicit diagnostic.
    _tested = !flag(@"benchmark.enabled");
    NSArray *params=lines(@"direct.conf"),*pair=lines(@"pair.conf");
    if(params.count<2||pair.count<2) {record(@"Pairing files missing");[NSApp terminate:nil];return;}
    _key=[[NSData alloc] initWithBase64EncodedString:pair[1] options:0];
    _number=(BluetoothRFCOMMChannelID)[params[1] intValue];
    if (_key.length!=32||_number<1||_number>30) {record(@"Invalid settings");[NSApp terminate:nil];return;}
    _rx=[NSMutableData data];
    _inflight=[NSMutableDictionary dictionary];
    _item=[NSStatusBar.systemStatusBar statusItemWithLength:NSVariableStatusItemLength];
    _item.button.image=[NSImage imageWithSystemSymbolName:@"arrow.left.arrow.right.circle" accessibilityDescription:@"KTC Direct"];
    NSMenu *menu=[NSMenu new];
    [menu addItemWithTitle:@"KTC Direct" action:nil keyEquivalent:@""];
    _label=[menu addItemWithTitle:@"连接中" action:nil keyEquivalent:@""];
    _measurement=[menu addItemWithTitle:@"等待测速" action:nil keyEquivalent:@""];
    [menu addItem:NSMenuItem.separatorItem];
    NSMenuItem *quit=[menu addItemWithTitle:@"退出经典蓝牙连接" action:@selector(quit) keyEquivalent:@""];
    quit.target=self;
    _item.menu=menu;
    _device=[IOBluetoothDevice deviceWithAddressString:params[0]];
    if(!_device) {record(@"Classic Bluetooth unavailable");[NSApp terminate:nil];return;}
    [NSTimer scheduledTimerWithTimeInterval:0.4 target:self selector:@selector(tick:) userInfo:nil repeats:YES];
    [self connect];
}
- (void)quit { _closing=YES;[self reset];[NSApp terminate:nil]; }
- (void)reset {
    _state=Disconnected;
    if(_listener){nw_listener_cancel(_listener);_listener=nil;}
    if(_socket){nw_connection_cancel(_socket);_socket=nil;}
    if(_channel){[_channel setDelegate:nil];[_channel closeChannel];_channel=nil;}
    [_inflight removeAllObjects];[_rx setLength:0];
    _retryAt=now()+2.0;
    if(_activity){[NSProcessInfo.processInfo endActivity:_activity];_activity=nil;}
}
- (void)connect {
    if(_closing||_state!=Disconnected)return;
    _started=_last=now();_state=Connecting;_tries++;
    [self status:[NSString stringWithFormat:@"正在连接经典蓝牙，已配对 %d",_device.isPaired]];
    IOBluetoothRFCOMMChannel *out=nil;
    IOReturn rc=[_device openRFCOMMChannelAsync:&out withChannelID:_number delegate:self];
    if(rc!=kIOReturnSuccess){record([NSString stringWithFormat:@"Open request failed %x",rc]);[self reset];return;}
    _channel=out;
}
- (void)rfcommChannelOpenComplete:(IOBluetoothRFCOMMChannel*)radio status:(IOReturn)err {
    if (_state!=Connecting)return;
    if(err!=kIOReturnSuccess){record([NSString stringWithFormat:@"Open failed %x",err]);[self reset];return;}
    _channel=radio;_state=Hello;_last=now();
    _activity=[NSProcessInfo.processInfo beginActivityWithOptions:NSActivityUserInitiatedAllowingIdleSystemSleep reason:@"Deskflow Bluetooth"];
    [self status:[NSString stringWithFormat:@"蓝牙已连接，MTU %d",radio.getMTU]];
}
- (void)rfcommChannelClosed:(IOBluetoothRFCOMMChannel*)radio {
    if(radio==_channel){[self status:@"蓝牙会话已结束"];[self reset];}
}
- (BOOL)send:(NSData*)data {
    if(!_channel || !_channel.isOpen)return NO;
    NSUInteger size=MIN((NSUInteger)_channel.getMTU,(NSUInteger)4096);
    if(size==0)return NO;
    for(NSUInteger i=0;i<data.length;i+=size){
        NSData *part=[data subdataWithRange:NSMakeRange(i,MIN(data.length-i,size))];
        if(_inflight.count>=96){record(@"Bluetooth backlog");[self reset];return NO;}
        NSUInteger ref=++_ticket;
        _inflight[@(ref)]=part;
        IOReturn e=[_channel writeAsync:(void*)part.bytes length:(UInt16)part.length refcon:(void*)ref];
        if(e!=kIOReturnSuccess){record([NSString stringWithFormat:@"Write failed %x",e]);[self reset];return NO;}
    }
    return YES;
}
- (void)rfcommChannelWriteComplete:(IOBluetoothRFCOMMChannel*)radio refcon:(void*)ref status:(IOReturn)e {
    if(radio!=_channel)return;
    [_inflight removeObjectForKey:@((NSUInteger)ref)];
    if(e!=kIOReturnSuccess){record(@"Radio write stopped");[self reset];}
}
- (void)rfcommChannelWriteComplete:(IOBluetoothRFCOMMChannel*)radio refcon:(void*)ref status:(IOReturn)e bytesWritten:(size_t)n {
    [self rfcommChannelWriteComplete:radio refcon:ref status:e];
}
- (NSData*)take:(NSUInteger)length {
    NSData *part=[_rx subdataWithRange:NSMakeRange(0,length)];
    [_rx replaceBytesInRange:NSMakeRange(0,length) withBytes:NULL length:0];return part;
}
- (void)echo {
    _state=Echo;
    uint8_t probe[16]={1};
    if(SecRandomCopyBytes(kSecRandomDefault,15,probe+1)!=errSecSuccess){[self reset];return;}
    _challenge=bytes(probe+1,15);
    _sent=now();[self send:bytes(probe,16)];
}
- (void)rfcommChannelData:(IOBluetoothRFCOMMChannel*)radio data:(void*)ptr length:(size_t)length {
    if (radio!=_channel||!length) return;
    _last=now();
    [_rx appendBytes:ptr length:length];
    while(_rx.length>0){
        if(_state==Hello&&_rx.length>=32){
            NSMutableData *ctx=[[self take:32] mutableCopy];
            uint8_t nonce[32];
            if(SecRandomCopyBytes(kSecRandomDefault,sizeof nonce,nonce)!=errSecSuccess){[self reset];return;}
            NSMutableData *out=[bytes(nonce,32) mutableCopy];[ctx appendData:out];
            [out appendData:tag(_key,0x43,ctx)];_proof=tag(_key,0x53,ctx);_state=Proof;
            if(![self send:out])return;
        }else if(_state==Proof&&_rx.length>=32){
            if(!matches([self take:32],_proof)){record(@"Peer validation failed");[self reset];return;}
            _tries=0;_rtt=[NSMutableArray array];[self status:@"Windows 已验证"];[self echo];
        }else if(_state==Echo&&_rx.length>=15){
            if(!matches([self take:15],_challenge)){[self reset];return;}
            [_rtt addObject:@((now()-_sent)*1000)];
            if(_rtt.count>=(_tested?1:50)){
                NSArray *s=[_rtt sortedArrayUsingSelector:@selector(compare:)];
                double med=[s[s.count/2] doubleValue],hi=[s[(s.count-1)*95/100] doubleValue];
                _measurement.title=[NSString stringWithFormat:@"往返 %.1f ms",med];
                if(!_tested || ++_samples%12==0)record([NSString stringWithFormat:@"RFCOMM RTT n=%lu median=%.2fms p95=%.2fms max=%.2fms",(unsigned long)s.count,med,hi,[s.lastObject doubleValue]]);
                if(!_tested){_state=Burst;_burstBegin=now();_burstCount=0;[self send:octet(2)];}
                else {[self becomeIdle];}
            }else dispatch_async(dispatch_get_main_queue(),^{if(self->_state==Echo)[self echo];});
        }else if(_state==Burst&&_rx.length>=160){
            NSData *frame=[self take:160];
            if(((uint8_t*)frame.bytes)[0]!=_burstCount){record(@"Test mismatch");[self reset];return;}
            if(++_burstCount==200){
                record([NSString stringWithFormat:@"Test received 200/200 packets, 32000 bytes in %.0fms",(now()-_burstBegin)*1000]);
                _tested=YES;[self becomeIdle];
            }
        }else if(_state==Starting){
            NSData *reply=[self take:1];
            if(!matches(reply,octet(3))||!_socket){[self reset];return;}
            _state=Streaming;[self status:@"Deskflow 正在使用经典蓝牙"];[self readLocal:_socket];
        }else if(_state==Streaming && _socket){
            NSData *payload=[self take:_rx.length];
            dispatch_data_t frame=dispatch_data_create(payload.bytes,payload.length,dispatch_get_main_queue(),^{(void)payload;});
            nw_connection_t current=_socket;
            nw_connection_send(current,frame,NW_CONNECTION_DEFAULT_MESSAGE_CONTEXT,true,^(nw_error_t err){
                if(err&&current==self->_socket)[self reset];
            });
        }else{if(_rx.length>8192)[self reset];return;}
    }
}
- (void)becomeIdle {
    _state=Idle;_last=now();if(![_label.title isEqualToString:@"经典蓝牙已就绪"])[self status:@"经典蓝牙已就绪"];
}
- (void)tick:(NSTimer*)timer {
    double t=now();
    if(flag(@"direct.stop")){[self quit];return;}
    if(_state==Disconnected&&t>_retryAt){
        if (_tries>=3){[self status:@"经典蓝牙暂不可用"];[self quit];return;}
        [self connect];return;
    }
    if(_state==Connecting && t-_started>45){record(@"Pairing timeout");[self reset];return;}
    if(_state!=Idle&&_state!=Disconnected&&_state!=Connecting&&_state!=Streaming&&t-_last>4){
        record(@"Peer timeout");[self reset];return;
    }
    if(_state==Idle){
        if (flag(@"direct.enabled")&&!_listener)[self listen];
        if(t-_last>1.5){_rtt=[NSMutableArray array];[self echo];}
    }
    if(_state==Streaming&&t-_last>18){record(@"No server traffic");[self reset];}
}
- (void)listen {
    nw_parameters_t parameters=nw_parameters_create_secure_tcp(NW_PARAMETERS_DISABLE_PROTOCOL,^(nw_protocol_options_t opts){nw_tcp_options_set_no_delay(opts,true);});
    nw_parameters_set_local_endpoint(parameters,nw_endpoint_create_host("127.0.0.1","24801"));
    nw_parameters_set_reuse_local_address(parameters,true);
    _listener=nw_listener_create(parameters);
    if(!_listener){record(@"Loopback unavailable");return;}
    nw_listener_set_queue(_listener,dispatch_get_main_queue());
    nw_listener_t current=_listener;
    nw_listener_set_state_changed_handler(current,^(nw_listener_state_t state,nw_error_t error){
        if(current!=self->_listener)return;
        if(state==nw_listener_state_ready)record(@"Listening on 127.0.0.1:24801");
        if(state==nw_listener_state_failed){record(@"Loopback failed");[self reset];}
    });
    nw_listener_set_new_connection_handler(current,^(nw_connection_t client){
        if (self->_socket || self->_state!=Idle){nw_connection_cancel(client);return;}
        self->_socket=client;self->_state=Starting;self->_last=now();
        nw_connection_set_queue(client,dispatch_get_main_queue());
        nw_connection_set_state_changed_handler(client,^(nw_connection_state_t st,nw_error_t err){
            if(self->_socket!=client)return;
            if(st==nw_connection_state_ready){[self send:octet(3)];}
            else if(st==nw_connection_state_failed||st==nw_connection_state_cancelled){[self reset];}
        });
        nw_connection_start(client);
    });
    nw_listener_start(current);
}
- (void)readLocal:(nw_connection_t)client {
    nw_connection_receive(client,1,4096,^(dispatch_data_t content,nw_content_context_t ctx,bool done,nw_error_t err){
        if(client!=self->_socket||self->_state!=Streaming)return;
        if(content){
            const void *p=NULL;size_t n=0;
            dispatch_data_t view=dispatch_data_create_map(content,&p,&n);
            if(n&&![self send:bytes(p,n)]){[self reset];return;}
            (void)view;
        }
        if(done||err){[self reset];return;}
        [self readLocal:client];
    });
}
@end
int main(void) {
    @autoreleasepool {
        baseDir=[NSHomeDirectory() stringByAppendingPathComponent:@"Library/Application Support/KtcDeskflowLink"];
        NSApplication *app=[NSApplication sharedApplication];
        KtcDirect *delegate=[KtcDirect new];
        app.activationPolicy=NSApplicationActivationPolicyAccessory;
        app.delegate=delegate;
        [app run];
    }
    return 0;
}
