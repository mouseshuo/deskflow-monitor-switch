using System;
using System.Diagnostics;
using System.IO;
using System.Linq;
using System.Net;
using System.Net.Sockets;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Threading;
using System.Threading.Tasks;
using Windows.Devices.Bluetooth;

// Native RFCOMM transport for the existing TLS connection. The only peer
// allowed to open the loopback stream holds the pairing key shared via SSH.
sealed class RadioEndpoint : EndPoint
{
    public override AddressFamily AddressFamily { get { return (AddressFamily)32; } }
    public ulong Address;
    public int Channel;
    public RadioEndpoint(ulong address, int channel) { Address = address; Channel = channel; }
    public override SocketAddress Serialize()
    {
        var a = new SocketAddress(AddressFamily, 30);
        var raw = BitConverter.GetBytes(Address);
        for (int i = 0; i < raw.Length; ++i) a[2+i] = raw[i];
        var ch = BitConverter.GetBytes(Channel);
        for (int i = 0; i < ch.Length; ++i) a[26+i] = ch[i];
        return a;
    }
    public override EndPoint Create(SocketAddress s)
    {
        if (s.Size < 30 || s.Family != AddressFamily) throw new ArgumentException();
        var bytes = new byte[30];
        for (int i = 0; i < 30; i++) bytes[i] = s[i];
        return new RadioEndpoint(BitConverter.ToUInt64(bytes, 2), BitConverter.ToInt32(bytes, 26));
    }
}

internal sealed partial class KtcDirect
{
    static readonly string root = AppDomain.CurrentDomain.BaseDirectory;
    static readonly object logSync = new object();
    static byte[] key;
    static volatile Socket active;
    // Only the authenticated radio helper creates this generation of the event.
    static readonly EventWaitHandle available = new EventWaitHandle(false,
        EventResetMode.ManualReset, @"Local\KtcDeskflowRadioWaiting");
    static void Log(string text)
    {
        lock(logSync)
        {
            string path = Path.Combine(root, "direct.log");
            try
            {
                if(File.Exists(path) && new FileInfo(path).Length > 200000) File.WriteAllText(path,"");
                File.AppendAllText(path, DateTime.Now.ToString("yyyy-MM-dd HH:mm:ss.fff ") + text + Environment.NewLine);
            }
            catch (IOException) { }
        }
    }
    static byte[] Read(Stream stream, int n)
    {
        var b = new byte[n];
        for (int i=0; i<n; )
        {
            int k=stream.Read(b,i,n-i);
            if (k==0) throw new EndOfStreamException();
            i+=k;
        }
        return b;
    }
    static byte[] Sign(byte direction,byte[] nonce)
    {
        using (var mac=new HMACSHA256(key))
            return mac.ComputeHash(new byte[] { 0x52, 0x46, direction }.Concat(nonce).ToArray());
    }
    static bool Equal(byte[] a, byte[] b)
    {
        if (a.Length!=b.Length) return false;
        int x=0;
        for(int i=0; i<a.Length; i++) x |= a[i]^b[i];
        return x==0;
    }
    sealed class Pace : IDisposable
    {
        [DllImport("kernel32.dll", CharSet=CharSet.Unicode)]
        static extern IntPtr CreateWaitableTimerEx(IntPtr a, string name, int flags, uint access);
        [DllImport("kernel32.dll")] static extern bool SetWaitableTimer(IntPtr h, ref long due, int period, IntPtr cb, IntPtr arg, bool resume);
        [DllImport("kernel32.dll")] static extern uint WaitForSingleObject(IntPtr h, uint timeout);
        [DllImport("kernel32.dll")] static extern bool CloseHandle(IntPtr h);
        readonly IntPtr timer = CreateWaitableTimerEx(IntPtr.Zero, null, 2, 0x100002);
        public void Wait(double milliseconds)
        {
            if(milliseconds<=0.1) return;
            long due=-(long)(milliseconds*10000);
            if(timer!=IntPtr.Zero && SetWaitableTimer(timer,ref due,0,IntPtr.Zero,IntPtr.Zero,false)) WaitForSingleObject(timer,30);
            else Thread.Sleep((int)Math.Ceiling(milliseconds));
        }
        public void Dispose(){if(timer!=IntPtr.Zero) CloseHandle(timer);}
    }

    // Use radio-sized writes. The first write after a pause is never delayed.
    static void Pump(TcpClient server, Stream radio, double minGapMs)
    {
        var input=server.GetStream();
        var stats=Stopwatch.StartNew();
        var pacing=Stopwatch.StartNew();
        var buf = new byte[640];
        int n, queued=0, total=0, packets=0; long longest=0;
        bool idle=true;
        using(var timer=new Pace())
        while((n=input.Read(buf,0,buf.Length))>0)
        {
            if(!idle && n<buf.Length) timer.Wait(minGapMs-pacing.Elapsed.TotalMilliseconds);
            while(n<buf.Length && server.Available>0)
            {
                int more=input.Read(buf,n,buf.Length-n);
                if(more==0)break;
                n+=more;
            }
            queued=Math.Max(queued,server.Available);
            idle=false;
            pacing.Restart();
            radio.Write(buf,0,n);
            longest=Math.Max(longest,pacing.ElapsedMilliseconds);
            total+=n;packets++;
            if(stats.ElapsedMilliseconds>5000)
            {
                if(total>1024 || queued>0 || longest>10)
                    Log(string.Format("Traffic {0} bytes in {1} writes, backlog={2}B, max write={3}ms",total,packets,queued,longest));
                queued=0;total=0;packets=0;longest=0;stats.Restart();
            }
        }
    }

    static void Service(Socket radio)
    {
        using (radio)
        using (var io = new NetworkStream(radio))
        {
            radio.ReceiveTimeout = 4000;
            radio.SendTimeout = 4000;
            var seed = new byte[32];
            using (var r = RandomNumberGenerator.Create()) r.GetBytes(seed);
            io.Write(seed,0,seed.Length);
            byte[] reply = Read(io,64);
            var context = seed.Concat(reply.Take(32)).ToArray();
            if (!Equal(Sign(0x43,context),reply.Skip(32).ToArray())) throw new InvalidDataException();
            byte[] decision = Sign(0x53,context);
            io.Write(decision,0,decision.Length);
            Log("Classic Bluetooth peer verified");
            var verified = Stopwatch.StartNew();
            int trial=0;
            while (true)
            {
                int tag = io.ReadByte();
                if (tag == -1) return;
                if (tag == 1)
                {
                    var a=Read(io,15); io.Write(a,0,15);
                    // Initial RTT sampling and the startup probe complete before
                    // the idle echo. Streaming mode never sends these probes.
                    if (verified.ElapsedMilliseconds >= 4000) available.Set();
                }
                else if (tag == 2 && trial++<4)
                {
                    int group=2, gap=13;
                    var burst = new byte[160*group];
                    var w=Stopwatch.StartNew();
                    using(var timer=new Pace())
                    for (int i = 0; i < 200; i+=group)
                    {
                        for(int j=0;j<group;j++)burst[j*160]=(byte)(i+j);
                        io.Write(burst,0,burst.Length);
                        timer.Wait((i/group+1)*gap-w.Elapsed.TotalMilliseconds);
                    }
                    Log("Benchmark group="+group+" interval="+gap+"ms");
                    Log("Test sent 32000 bytes in " + w.ElapsedMilliseconds + "ms");
                }
                else if (tag == 3 && File.Exists(Path.Combine(root, "direct.enabled"))) break;
                else return;
            }
#if BLUETOOTH_DIAGNOSTICS
            available.Reset();
            io.WriteByte(3);
            TestRadio(io);
#else
            available.Reset();
            using (var local = new TcpClient(AddressFamily.InterNetwork))
            {
                local.NoDelay = true;
                local.Connect(IPAddress.Loopback,24800);
                radio.ReceiveTimeout=0;
                Log("Deskflow connected through Classic Bluetooth");
                io.WriteByte(3);
                var stream = local.GetStream();
                // The optimized core already samples absolute coordinates. Only
                // combine near-simultaneous writes, without delaying idle input.
                double gap = File.Exists(Path.Combine(root,"smooth.active")) ? 1.0 : 12.8;
                Log("Minimum stream write interval " + gap + "ms");
                var a = Task.Run(() => Pump(local,io,gap));
                var b = Task.Run(() => io.CopyTo(stream,4096));
                Task.WaitAny(a,b);
                local.Close();radio.Close();
                try { Task.WaitAll(new[] { a, b }, 1500); } catch (AggregateException) { }
                Log("Deskflow closed");
            }
#endif
        }
    }

    static void Run()
    {
        string file = Path.Combine(root,"direct.conf");
        var pairing=File.ReadAllLines(Path.Combine(root,"pair.conf"));
        if(pairing.Length!=2)throw new InvalidDataException("Invalid pairing file");
        key=Convert.FromBase64String(pairing[1]);
        if(key.Length!=32)throw new InvalidDataException();
        var a=BluetoothAdapter.GetDefaultAsync().AsTask().GetAwaiter().GetResult();
        if (a == null || !a.IsClassicSupported) throw new NotSupportedException();
        ulong addr = a.BluetoothAddress;
        int ch = -1;
        if(File.Exists(file))
        {
            var route=File.ReadAllLines(file);
            if(route.Length!=2 || !int.TryParse(route[1],out ch) || ch<1 || ch>30)
                throw new InvalidDataException("Invalid Bluetooth route");
        }
        using (var server = new Socket((AddressFamily)32, SocketType.Stream, (ProtocolType)3))
        {
            server.SetSocketOption((SocketOptionLevel)3, (SocketOptionName)2, 1);
            server.Bind(new RadioEndpoint(addr,ch));
            server.Listen(1);
            var here=(RadioEndpoint)server.LocalEndPoint;
            if (here.Channel<=0 || here.Channel>30) throw new InvalidDataException("Bad service channel");
            var m = addr.ToString("X12");
            var formatted = string.Join("-",Enumerable.Range(0,6).Select(i=>m.Substring(i*2,2)));
            File.WriteAllText(file,formatted + "\n" + here.Channel + "\n",System.Text.Encoding.ASCII);
            Log("Ready for Classic Bluetooth, channel " + here.Channel);
            using(var stop = new Timer(_ => {
                if(File.Exists(Path.Combine(root,"direct.stop")))
                {
                    try { var p=active; if(p!=null) p.Close(); } catch(Exception) {}
                }
            },null,800,500)) while (!File.Exists(Path.Combine(root,"direct.stop")))
            {
                if (!server.Poll(500000,SelectMode.SelectRead)) continue;
                try {active=server.Accept();Service(active);}
                catch (Exception e) {Log("Connection ended: "+e.GetType().Name+" "+e.HResult);}
                finally {available.Reset();active=null;}
            }
        }
    }
    static int Main()
    {
        bool owner;
        using(var guard = new Mutex(true,@"Local\KtcDeskflowDirect",out owner))
        {
            if(!owner) return 0;
            try {Run();return 0;}
            catch(Exception e) {Log("Unavailable: "+e.GetType().Name+" "+e.Message);return 1;}
        }
    }
}
