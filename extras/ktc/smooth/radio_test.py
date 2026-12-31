"""Measure delivery of numbered synthetic 34-byte frames over the existing private link."""
import socket, time, statistics, struct, json, math, sys
from bisect import bisect_right
from collections import defaultdict

def pct(vals, p):
    return round(sorted(vals)[int((len(vals)-1)*p/100)], 2)

def recv_n(s, n):
    buf = bytearray()
    while len(buf)<n:
        data=s.recv(n-len(buf))
        if not data: raise ConnectionError("end of stream")
        buf.extend(data)
    return buf

def measure(s):
    s.sendall(b'*')
    header = recv_n(s,7)
    rate, count = int(header[:3]), int(header[3:])
    assert 0 < rate <= 1000 and 0 < count <= 6000
    buf, stamps, origin, seen = bytearray(), [], [], []
    n = 0
    while n<count:
        b = s.recv(8192)
        arrival = time.monotonic_ns() / 1e6
        if not b: raise ConnectionError("closed")
        buf.extend(b)
        if len(buf)>=34:
            seen.append(arrival)
        while len(buf)>=34:
            seq, t = struct.unpack_from('<id',buf)
            assert seq==n, (seq,n)
            n+=1
            stamps.append(arrival)
            origin.append(t)
            del buf[:34]
    assert len(buf)==0
    dt = [b-a for a,b in zip(seen,seen[1:])]
    offsets = [a-b for a,b in zip(stamps,origin)]
    baseline = min(offsets)
    # Estimate fresh 72 Hz frames over 12 scanout phases. Sample the latest
    # arrived position. Subtract the minimum observed offset, not a fake RTT.
    age = []
    repeated, scans = 0, 0
    for phase in range(12):
        prev = -1
        t = stamps[0]+100+phase*(1000/72)/12
        while t<stamps[-1]-10:
            ix = bisect_right(stamps,t)-1
            repeated += (ix==prev)
            scans+=1
            prev=ix
            age.append(t-origin[ix]-baseline)
            t+=1000/72
    return dict(rate=rate,frames=count,writes=len(seen),span=round(stamps[-1]-stamps[0]),
                rx_hz=round((len(seen)-1)*1000/(stamps[-1]-stamps[0]),1),
                gap50=pct(dt,50),gap95=pct(dt,95),gap99=pct(dt,99),worst=pct(dt,100),
                repeat72=round(100*repeated/scans,2),age50=pct(age,50),age95=pct(age,95),
                drift=round(offsets[-1]-offsets[0],2))

def main():
    result=[]
    with socket.create_connection(('127.0.0.1',24801),timeout=8) as s:
        s.setsockopt(socket.IPPROTO_TCP,socket.TCP_NODELAY,1)
        s.sendall(b'KTCtest1')
        for n in range(12):
            r=measure(s)
            print(json.dumps(r),flush=True)
            result.append(r)
            time.sleep(.12)
        assert recv_n(s,1)==b'c'
    if len(sys.argv)>1:
        with open(sys.argv[1],'w') as f:
            json.dump(result,f,indent=2)

if __name__=='__main__':
    main()
