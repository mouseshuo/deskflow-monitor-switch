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

    static void Main(string[] args)
    {
        var dir = args[0];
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
