using System;
using System.Diagnostics;
using System.Globalization;
using System.IO;
using System.IO.Pipes;
using System.Text;

namespace KtcDeskflowSwitch
{
    // The per-user core and the installed Deskflow service are mutually exclusive.
    // Only the explicitly configured copy inside Smooth is managed by this tray.
    internal sealed class DesktopCore : IDisposable
    {
        static readonly string Root = AppDomain.CurrentDomain.BaseDirectory;
        static readonly string Folder = Path.Combine(Root, "Smooth");
        static readonly string Exe = Path.Combine(Folder, "deskflow-core.exe");
        static readonly string RateFile = Path.Combine(Folder, "rate.txt");
        static readonly string Active = Path.Combine(Root, "Bluetooth", "smooth.active");
        static readonly string Settings = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData),
            "Deskflow", "Deskflow.conf");
        readonly System.Windows.Forms.Timer _watch = new System.Windows.Forms.Timer { Interval = 1800 };
        readonly Stopwatch _sinceStart = Stopwatch.StartNew();
        Process _process;
        int _failures;
        int _rate;
        public string Status { get; private set; }
        public static bool Enabled { get { return File.Exists(RateFile); } }

        internal static int ParseRate(string value)
        {
            int n;
            return int.TryParse((value ?? "").Trim(), NumberStyles.None, CultureInfo.InvariantCulture, out n)
                && n >= 60 && n <= 240 ? n : 0;
        }

        static bool IsOurCore(Process p)
        {
            try
            {
                using (var self = Process.GetCurrentProcess())
                {
                    return p.SessionId == self.SessionId &&
                           string.Equals(p.MainModule.FileName, Exe, StringComparison.OrdinalIgnoreCase);
                }
            }
            catch (System.ComponentModel.Win32Exception) { return false; }
            catch (InvalidOperationException) { return false; }
        }

        static Process Find(out bool other)
        {
            other = false;
            Process match = null;
            foreach (var p in Process.GetProcessesByName("deskflow-core"))
            {
                try
                {
                    if (p.HasExited) continue;
                    if (!IsOurCore(p)) { other = true; continue; }
                    if (match != null) { other = true; continue; }
                    match = p;
                }
                catch (System.ComponentModel.Win32Exception) { other = true; }
                catch (InvalidOperationException) { }
                finally { if (!object.ReferenceEquals(p, match)) p.Dispose(); }
            }
            return match;
        }

        static void Mark(int pid)
        {
            if (pid == 0) { if (File.Exists(Active)) File.Delete(Active); return; }
            if (Directory.Exists(Path.GetDirectoryName(Active)))
                File.WriteAllText(Active, pid.ToString(CultureInfo.InvariantCulture), Encoding.ASCII);
        }

        [System.Runtime.InteropServices.StructLayout(System.Runtime.InteropServices.LayoutKind.Sequential)]
        struct LastInput { public uint size, tick; }

        [System.Runtime.InteropServices.DllImport("user32.dll")]
        static extern bool GetLastInputInfo(ref LastInput info);

        readonly Func<bool> _canChange;
        readonly System.Net.IPAddress _peer;
        readonly Stopwatch _cooldown = new Stopwatch();
        bool _attempted;
        System.Threading.Tasks.Task<bool> _switch;

        internal static bool CanReturn(bool radioWaiting, bool onWindows, uint idleMs, int sessions, bool matches)
        {
            return radioWaiting && onWindows && idleMs >= 8000 && sessions == 1 && matches;
        }

        static bool Waiting()
        {
            System.Threading.EventWaitHandle ready;
            if (!System.Threading.EventWaitHandle.TryOpenExisting(@"Local\KtcDeskflowRadioWaiting", out ready))
                return false;
            using (ready) return ready.WaitOne(0);
        }

        bool ShouldReturn()
        {
            if (_peer == null) return false;
            if (!Waiting()) { _attempted = false; return false; }
            if (!Enabled || !LinkProcess.Installed || _attempted || (_cooldown.IsRunning && _cooldown.ElapsedMilliseconds < 90000)) return false;
            var info = new LastInput { size=8 };
            if (!_canChange() || !GetLastInputInfo(ref info)) return false;
            uint idle = unchecked((uint)Environment.TickCount - info.tick);
            if (idle < 8000) return false;
            int sessions = 0;
            bool matched = false;
            try
            {
                foreach (var tcp in System.Net.NetworkInformation.IPGlobalProperties.GetIPGlobalProperties().GetActiveTcpConnections())
                {
                    if (tcp.LocalEndPoint.Port != 24800 ||
                        tcp.State != System.Net.NetworkInformation.TcpState.Established) continue;
                    sessions++;
                    if (tcp.RemoteEndPoint.Address.Equals(_peer)) matched = true;
                }
            }
            catch (System.Net.NetworkInformation.NetworkInformationException) { return false; }
            return CanReturn(Waiting(), _canChange(), idle, sessions, matched);
        }

        // The client keeps its current address after a disconnect. A single
        // missed retry makes it select the first address (the local radio).
        void ReturnToBluetooth()
        {
            _attempted = true;
            _cooldown.Restart();
            Status = "蓝牙已恢复，正在重连";
            AppLogger.Log("Idle fallback session, returning to authenticated Bluetooth");
            _switch = System.Threading.Tasks.Task.Run(() =>
            {
                if (!Waiting() || !_canChange()) return false;
                var info = new LastInput { size=8 };
                if (!GetLastInputInfo(ref info) || unchecked((uint)Environment.TickCount - info.tick) < 8000) return false;
                return StopOwned();
            });
        }

        public DesktopCore(Func<bool> canChange)
        {
            _canChange = canChange;
            var peerFile = Path.Combine(Folder, "fallback-peer.txt");
            try
            {
                if (File.Exists(peerFile)) System.Net.IPAddress.TryParse(File.ReadAllText(peerFile).Trim(), out _peer);
            }
            catch (IOException) { }
            catch (UnauthorizedAccessException) { }
            Status = "Deskflow 由原版应用管理";
            _watch.Tick += (s,e) => Check();
            Start();
        }

        void Start()
        {
            try
            {
                if (!Enabled) { Mark(0); return; }
                _rate = ParseRate(File.ReadAllText(RateFile));
                if (_rate == 0 || !File.Exists(Exe) || !File.Exists(Settings))
                    throw new InvalidOperationException("Check Smooth/rate.txt, desktop core and Deskflow settings.");
                bool other;
                _process = Find(out other);
                if (other)
                {
                    if (_process != null) { _process.Dispose(); _process = null; }
                    Mark(0);
                    Status = "已有 Deskflow 正在运行";
                    AppLogger.Log("External Deskflow instance present, skipped desktop core");
                    return;
                }
                if (_process == null)
                {
                    var info = new ProcessStartInfo(Exe, "server --settings \"" + Settings + "\"") {
                        UseShellExecute=false, CreateNoWindow=true, WorkingDirectory=Folder, WindowStyle=ProcessWindowStyle.Hidden
                    };
                    info.EnvironmentVariables["DESKFLOW_REMOTE_MOUSE_HZ"] = _rate.ToString(CultureInfo.InvariantCulture);
                    _process = Process.Start(info);
                    if (_process == null) throw new InvalidOperationException("Could not start desktop core.");
                }
                _sinceStart.Restart();
                _watch.Start();
                Mark(_process.Id);
                AppLogger.Log("Deskflow desktop pid=" + _process.Id + " remote motion=" + _rate + "Hz");
                Status = "Deskflow 低延迟模式 · " + _rate + " Hz";
            }
            catch (Exception ex)
            {
                Status = "Deskflow 启动异常，请查看日志";
                AppLogger.Log("Deskflow startup: " + ex.Message);
                try { Mark(0); } catch (Exception) { }
            }
        }

        void Check()
        {
            try
            {
                if (_switch != null)
                {
                    if (!_switch.IsCompleted) return;
                    var finished = _switch;
                    _switch = null;
                    if (finished.Status == System.Threading.Tasks.TaskStatus.RanToCompletion && finished.Result)
                    {
                        _watch.Stop();
                        _process.Dispose();
                        _process = null;
                        Start();
                        return;
                    }
                    AppLogger.Log("Returning to Bluetooth deferred");
                    Status = "Deskflow 低延迟模式 · " + _rate + " Hz";
                }
                if (_process == null) return;
                if (!_process.HasExited)
                {
                    try { if (ShouldReturn()) ReturnToBluetooth(); }
                    catch (UnauthorizedAccessException) { /* The radio is not owned by this session. */ }
                    return;
                }
                _watch.Stop();
                int code = _process.ExitCode;
                _process.Dispose();
                _process = null;
                Mark(0);
                AppLogger.Log("Deskflow desktop exit code=" + code);
                if (_sinceStart.Elapsed.TotalMinutes >= 2) _failures = 0;
                // A clean external stop is intentional. Bound restarts on crashes.
                if (code != 0 && ++_failures <= 3 && Enabled) Start();
                else Status = code == 0 ? "Deskflow 已退出" : "Deskflow 多次退出，请查看日志";
            }
            catch (Exception ex)
            {
                _watch.Stop();
                AppLogger.Log("Deskflow status: " + ex.Message);
            }
        }

        // A remote session may begin while a Bluetooth promotion is in progress.
        static readonly object StopLock = new object();
        public static bool StopOwned()
        {
            lock (StopLock) return StopOwnedCore();
        }

        static bool StopOwnedCore()
        {
            try
            {
                bool other;
                using (Process p = Find(out other))
                {
                    if (p == null) { Mark(0); return true; }
                    if (other || !IsOurCore(p)) return false;
                    using (var pipe = new NamedPipeClientStream(".", "deskflow-core", PipeDirection.InOut, PipeOptions.Asynchronous))
                    {
                        pipe.Connect(1200);
                        using (var reader = new StreamReader(pipe, Encoding.UTF8))
                        {
                            const string version = "1.27.0.43+f9db2f5d-ktc4";
                            var hello = Encoding.UTF8.GetBytes("hello=" + version + "\n");
                            pipe.Write(hello,0,hello.Length);
                            pipe.Flush();
                            var read = reader.ReadLineAsync();
                            if (!read.Wait(1400) || read.Result != "hello=" + version || !IsOurCore(p))
                                throw new InvalidOperationException("Unexpected Deskflow desktop IPC response.");
                            byte[] stop = Encoding.ASCII.GetBytes("stop\n");
                            pipe.Write(stop,0,stop.Length);
                            pipe.Flush();
                            if (!p.WaitForExit(4000)) throw new TimeoutException("Desktop core still running.");
                        }
                    }
                    Mark(0);
                    AppLogger.Log("Deskflow desktop stopped");
                    return true;
                }
            }
            catch (Exception ex)
            {
                AppLogger.Log("Deskflow shutdown: " + ex.Message);
                return false;
            }
        }

        public void Dispose()
        {
            _watch.Stop();
            _watch.Dispose();
            if (_process != null) { _process.Dispose(); _process = null; }
        }
    }
}
