// Diagnostic build only. No Deskflow connection, no keyboard or mouse input.
using System;
using System.Diagnostics;
using System.IO;
using System.Net;
using System.Net.Sockets;
using System.Text;
using System.Threading.Tasks;

internal sealed partial class KtcDirect
{
    static void TestRadio(Stream radio)
    {
        if (Encoding.ASCII.GetString(Read(radio,8)) != "KTCtest1") return;
#if SHORT_SWEEP
        var rates = new [] { 500, 125, 100, 144, 90, 160, 500, 160, 90, 144, 100, 125 };
        const int seconds = 3;
#else
        var rates = new [] { 125, 200, 120, 500, 180, 110, 200, 125, 110, 180, 500, 120 };
        const int seconds = 5;
#endif
        foreach (int rate in rates)
        {
            if (radio.ReadByte() != 42) return;
            int frames = rate * seconds;
            double minGap = rate == 500 ? 12.8 : 1.0;
            byte[] header = Encoding.ASCII.GetBytes(string.Format("{0:D3}{1:D4}",rate,frames));
            radio.Write(header,0,header.Length);
            var listen = new TcpListener(IPAddress.Loopback,0);
            listen.Start(1);
            try
            {
                using(var source = new TcpClient(AddressFamily.InterNetwork))
                {
                    source.NoDelay = true;
                    source.Connect((IPEndPoint)listen.LocalEndpoint);
                    using(var sink = listen.AcceptTcpClient())
                    using(var timer = new Pace())
                    {
                        sink.NoDelay = true;
                        var pump = Task.Run(()=>Pump(sink,radio,minGap));
                        var stream=source.GetStream();
                        var frame=new byte[34];
                        var watch=Stopwatch.StartNew();
                        for (int i=0; i<frames; ++i)
                        {
                            timer.Wait(1000.0*i/rate-watch.Elapsed.TotalMilliseconds);
                            Buffer.BlockCopy(BitConverter.GetBytes(i),0,frame,0,4);
                            Buffer.BlockCopy(BitConverter.GetBytes(watch.Elapsed.TotalMilliseconds),0,frame,4,8);
                            stream.Write(frame,0,frame.Length);
                        }
                        source.Client.Shutdown(SocketShutdown.Send);
                        if(!pump.Wait(6000)) throw new TimeoutException();
                        Log("Test flow " + rate + "Hz, " + frames + " packets, " + watch.ElapsedMilliseconds + "ms");
                    }
                }
            }
            finally { listen.Stop(); }
        }
        radio.WriteByte(99);
    }
}
