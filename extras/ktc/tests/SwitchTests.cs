using System;
using System.IO;
using System.Text;
using System.Collections.Generic;
using System.Threading;
using KtcDeskflowSwitch;

internal static class SwitchTests
{
    static int count;
    static void Check(bool ok, string name)
    {
        if (!ok) throw new Exception(name);
        count++;
    }

    static void CheckRemoteSessions()
    {
        Check(RemoteSessionProbe.Classify(true,false,false,false)==null, "idle UU service");
        Check(RemoteSessionProbe.Classify(false,true,true,true)==null, "no host in this login");
        Check(RemoteSessionProbe.Classify(true,true,false,false)!=null, "UU virtual display");
        Check(RemoteSessionProbe.Classify(true,false,true,false)!=null, "UU display session without NVENC");
        Check(RemoteSessionProbe.Classify(true,false,false,true)!=null, "host encoder before display cache");
        var local = new SessionGate();
        Check(!local.Update(false,0), "start sharing immediately on local login");
        Check(local.Update(true,400), "pause running core on first positive sample");
        Check(local.Update(false,800) && local.Update(false,5799), "keep paused during short dropout");
        Check(local.Update(true,5800) && local.Update(false,6100), "reconnect cancels pending resume");
        Check(local.Update(false,11099) && !local.Update(false,11100), "resume after five clear seconds");
        Check(!local.Update(false,26000), "idle remains local");
        var startup = new SessionGate();
        Check(startup.Update(true,0), "live remote session at tray startup");
        Check(startup.Update(false,100) && startup.Update(null,5000), "probe failure is not disconnect");
        Check(startup.Update(false,5500) && !startup.Update(false,10500), "require fresh clear interval");
        Check(new SessionGate().Update(null,0), "unknown startup never enables a core");

        // Replay the observed disconnect, reconnect and late display cache.
        var replay = new SessionGate();
        int pauses=0, resumes=0;
        bool? last = null;
        for (int ms=0;ms<=23000;ms+=500)
        {
            bool encoder = ms<1000 || ms>=17500;
            bool cache = ms<1000 || ms>=20000;
            bool pause = replay.Update(RemoteSessionProbe.Classify(true,false,cache,encoder)!=null,ms);
            if (pause!=last) { if (pause) pauses++; else resumes++; last=pause; }
            Check(pause == (ms<6000 || ms>=17500), "recorded session at "+ms);
        }
        Check(pauses==2 && resumes==1,"one transition per connection change");
    }

    static void Main(string[] args)
    {
        var dir = args[0];
        CheckRemoteSessions();
        Check(DesktopCore.ParseRate(null)==0 && DesktopCore.ParseRate("")==0, "no desktop config");
        Check(DesktopCore.ParseRate("125\n")==125 && DesktopCore.ParseRate("120")==120, "supported rates");
        Check(DesktopCore.ParseRate("60")==60 && DesktopCore.ParseRate("240")==240, "rate limits");
        Check(DesktopCore.ParseRate("59")==0 && DesktopCore.ParseRate("241")==0, "out of range");
        Check(DesktopCore.ParseRate("125hz")==0 && DesktopCore.ParseRate("-2")==0, "invalid rate");
        Check(DesktopCore.CanReturn(true,true,8000,1,true), "promote only verified idle radio");
        Check(!DesktopCore.CanReturn(false,true,10000,1,true), "radio not ready");
        Check(!DesktopCore.CanReturn(true,false,10000,1,true), "Mac in use or UU active");
        Check(!DesktopCore.CanReturn(true,true,7999,1,true), "recent input");
        Check(!DesktopCore.CanReturn(true,true,10000,2,true), "no interruption with multiple peers");
        Check(!DesktopCore.CanReturn(true,true,10000,1,false), "other peer");
        Check(!DesktopCore.CanReturn(true,true,10000,0,true), "no peer");
        string host = Environment.MachineName;
        string toMac = "[t] INFO: switch from \"" + host + "\" to \"laptop.test\" at 2047,560";
        string toWin = "[t] INFO: switch from \"laptop.test\" to \"" + host + "\" at 1,128";
        Check(DeskflowLogWatcher.ParseSide(toMac,host) == true, "Mac handoff");
        Check(DeskflowLogWatcher.ParseSide(toWin,host) == false, "Windows handoff");
        Check(DeskflowLogWatcher.ParseSide("leaving computer",host) == true, "leave local");
        Check(DeskflowLogWatcher.ParseSide("entering computer",host) == false, "enter local");
        Check(DeskflowLogWatcher.ParseSide("leaving screen",host) == true, "legacy leave");
        Check(DeskflowLogWatcher.ParseSide("entering screen",host) == false, "legacy enter");
        Check(DeskflowLogWatcher.ParseSide("disconnecting client \"Mac\"",host) == false, "reset after disconnect");
        Check(DeskflowLogWatcher.ParseSide("INFO: local layouts: zh, en",host) == false, "reset after restart");
        Check(!DeskflowLogWatcher.ParseSide("ignored computer \"mac\" update of clipboard",host).HasValue, "ignore clipboard");
        Check(!DeskflowLogWatcher.ParseSide("WARNING: remote layouts",host).HasValue, "ignore warning");
        Check(UuGuard.IsViewer("GameViewer") && UuGuard.IsViewer("gameviewerplayer"), "UU foreground");
        Check(!UuGuard.IsViewer("GameViewerServer") && !UuGuard.IsViewer("GameViewerService") && !UuGuard.IsViewer("Explorer"), "UU background processes");
        var a = new Native.RECT { Left=8,Top=0,Right=5120,Bottom=1600 };
        var b = a; b.Left=0;
        Check(UuGuard.Same(a,a) && !UuGuard.Same(a,b), "do not clear another program's clipping");

        string configPath = Path.Combine(dir,"config.ini");
        File.WriteAllText(configPath,"[monitor]\nmonitor_id=SKG27B6\n[behavior]\ntrigger_mode=click\ncooldown_ms=-20\nhandoff_hint=false\nguard_uu=true\nskip_hidden_desktop=true\n");
        AppConfig cfg = AppConfig.Load(configPath);
        Check(cfg.CooldownMs==450 && cfg.WinInput==15 && cfg.MacInput==18, "configuration defaults");
        Check(cfg.TriggerMode=="click" && !cfg.HandoffHint && cfg.GuardUU && cfg.SkipHiddenDesktop,"configuration flags");
        cfg.Save();
        var reloaded=AppConfig.Load(configPath);
        Check(reloaded.MonitorId=="SKG27B6" && !reloaded.HandoffHint && reloaded.GuardUU,"configuration saved");
        string log=Path.Combine(dir,"deskflow.log");
        File.WriteAllText(log,toMac+"\nleaving computer\n"+toWin+"\nentering computer\n");
        var got = new List<string>();
        using (var ready = new AutoResetEvent(false))
        using (var watcher = new DeskflowLogWatcher(log))
        {
            watcher.ScreenSideChanged+=(remote,name,initial) => {
                lock(got)got.Add((initial?"initial ":"live ")+(remote?"Mac":"Win"));
                ready.Set();
            };
            watcher.Start();
            Check(ready.WaitOne(1800),"watcher ready");
            lock(got)Check(got.Count==1 && got[0]=="initial Win","history is folded");
            File.AppendAllText(log,"[t] INFO: leaving comp");
            watcher.Refresh();
            lock(got)Check(got.Count==1,"partial line ignored");
            File.AppendAllText(log,"uter\n");
            watcher.Refresh();
            lock(got)Check(got.Count==2 && got[1]=="live Mac","click refresh sees new side before next poll");
            File.AppendAllText(log,toMac+"\nleaving computer\n");
            watcher.Refresh();
            lock(got)Check(got.Count==2,"duplicate report ignored");
            File.AppendAllText(log,toWin+"\nentering computer\n");
            watcher.Refresh();
            lock(got)Check(got.Count==3 && got[2]=="live Win","return to Windows");
            File.WriteAllText(log,"leaving computer\n");
            watcher.Refresh();
            lock(got)Check(got.Count==4 && got[3]=="initial Mac","rotation does not replay actions");
            File.AppendAllText(log,"INFO: stopped server\n");
            watcher.Refresh();
            lock(got)Check(got.Count==5 && got[4]=="live Win","stopped server releases remote");
        }
        Console.WriteLine("Passed " + count + " checks. No real mouse input, network connection or DDC write used.");
    }
}
