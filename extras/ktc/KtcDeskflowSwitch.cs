using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Drawing;
using System.Drawing.Drawing2D;
using System.IO;
using System.Runtime.InteropServices;
using System.Text;
using System.Text.RegularExpressions;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;

namespace KtcDeskflowSwitch
{
    static class Native
    {
        public const int WM_INPUT = 0x00FF;
        public const int WM_HOTKEY = 0x0312;

        public const uint RID_INPUT = 0x10000003;
        public const uint RIM_TYPEMOUSE = 0;
        public const uint RIDEV_INPUTSINK = 0x00000100;
        public const ushort RI_MOUSE_LEFT_BUTTON_DOWN = 0x0001;

        public const uint MOD_ALT = 0x0001;
        public const uint MOD_CONTROL = 0x0002;
        public const uint MOD_NOREPEAT = 0x4000;

        public const uint MONITOR_DEFAULTTONEAREST = 2;
        public const uint RIDEV_REMOVE = 1;

        [StructLayout(LayoutKind.Sequential)]
        public struct RAWINPUTDEVICE
        {
            public ushort usUsagePage;
            public ushort usUsage;
            public uint dwFlags;
            public IntPtr hwndTarget;
        }

        [StructLayout(LayoutKind.Sequential)]
        public struct RAWINPUTHEADER
        {
            public uint dwType;
            public uint dwSize;
            public IntPtr hDevice;
            public IntPtr wParam;
        }

        [StructLayout(LayoutKind.Sequential)]
        public struct POINT
        {
            public int X;
            public int Y;
        }

        [StructLayout(LayoutKind.Sequential)]
        public struct RECT
        {
            public int Left, Top, Right, Bottom;
        }

        [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Auto)]
        public struct MONITORINFOEX
        {
            public int cbSize;
            public RECT rcMonitor;
            public RECT rcWork;
            public uint dwFlags;
            [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 32)]
            public string szDevice;
        }

        [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Auto)]
        public struct PHYSICAL_MONITOR
        {
            public IntPtr hPhysicalMonitor;
            [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 128)]
            public string szPhysicalMonitorDescription;
        }

        public delegate bool MonitorEnumProc(IntPtr hMonitor, IntPtr hdcMonitor, ref RECT lprcMonitor, IntPtr dwData);

        [StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)]
        public struct DISPLAY_DEVICE
        {
            public int cb;
            [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 32)] public string DeviceName;
            [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 128)] public string DeviceString;
            public int StateFlags;
            [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 128)] public string DeviceID;
            [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 128)] public string DeviceKey;
        }

        [DllImport("user32.dll", CharSet = CharSet.Unicode)]
        public static extern bool EnumDisplayDevices(string name, uint index, ref DISPLAY_DEVICE device, uint flags);

        [DllImport("user32.dll", CharSet = CharSet.Unicode)]
        public static extern IntPtr FindWindowEx(IntPtr hwndParent, IntPtr childAfter, string className, string windowName);

        [DllImport("user32.dll")]
        public static extern bool PostMessage(IntPtr window, int message, IntPtr wParam, IntPtr lParam);

        [DllImport("user32.dll")]
        public static extern bool SetCursorPos(int x, int y);

        [DllImport("user32.dll")]
        public static extern IntPtr SetThreadDpiAwarenessContext(IntPtr context);

        [DllImport("user32.dll", SetLastError = true)]
        public static extern bool RegisterRawInputDevices(RAWINPUTDEVICE[] pRawInputDevices, uint uiNumDevices, uint cbSize);

        [DllImport("user32.dll", SetLastError = true)]
        public static extern uint GetRawInputData(IntPtr hRawInput, uint uiCommand, IntPtr pData, ref uint pcbSize, uint cbSizeHeader);

        [DllImport("user32.dll")]
        public static extern bool GetCursorPos(out POINT lpPoint);

        [DllImport("user32.dll")]
        public static extern IntPtr MonitorFromPoint(POINT pt, uint dwFlags);

        [DllImport("user32.dll")]
        public static extern bool EnumDisplayMonitors(IntPtr hdc, IntPtr lprcClip, MonitorEnumProc lpfnEnum, IntPtr dwData);

        [DllImport("user32.dll", CharSet = CharSet.Auto)]
        public static extern bool GetMonitorInfo(IntPtr hMonitor, ref MONITORINFOEX lpmi);

        [DllImport("user32.dll", SetLastError = true)]
        public static extern bool RegisterHotKey(IntPtr hWnd, int id, uint fsModifiers, uint vk);

        [DllImport("user32.dll", SetLastError = true)]
        public static extern bool UnregisterHotKey(IntPtr hWnd, int id);

        [DllImport("user32.dll", SetLastError = true)]
        public static extern bool DestroyIcon(IntPtr hIcon);

        [DllImport("user32.dll")]
        public static extern short GetAsyncKeyState(int vKey);

        [DllImport("user32.dll")]
        public static extern IntPtr GetForegroundWindow();

        [DllImport("user32.dll")]
        public static extern uint GetWindowThreadProcessId(IntPtr hwnd, out uint processId);

        [DllImport("user32.dll")]
        public static extern bool GetClipCursor(out RECT rect);

        [DllImport("user32.dll", SetLastError = true)]
        public static extern bool ClipCursor(ref RECT rect);

        [DllImport("user32.dll", EntryPoint = "ClipCursor")]
        public static extern bool ClearClip(IntPtr none);

        [DllImport("dxva2.dll", SetLastError = true)]
        public static extern bool GetNumberOfPhysicalMonitorsFromHMONITOR(IntPtr hMonitor, out uint pdwNumberOfPhysicalMonitors);

        [DllImport("dxva2.dll", SetLastError = true, CharSet = CharSet.Auto)]
        public static extern bool GetPhysicalMonitorsFromHMONITOR(IntPtr hMonitor, uint dwPhysicalMonitorArraySize, [Out] PHYSICAL_MONITOR[] pPhysicalMonitorArray);

        [DllImport("dxva2.dll", SetLastError = true)]
        public static extern bool DestroyPhysicalMonitors(uint dwPhysicalMonitorArraySize, PHYSICAL_MONITOR[] pPhysicalMonitorArray);

        [DllImport("dxva2.dll", SetLastError = true)]
        public static extern bool GetVCPFeatureAndVCPFeatureReply(IntPtr hMonitor, byte bVCPCode, IntPtr pvct, out uint pdwCurrentValue, out uint pdwMaximumValue);

        [DllImport("dxva2.dll", SetLastError = true)]
        public static extern bool SetVCPFeature(IntPtr hMonitor, byte bVCPCode, uint dwNewValue);
    }

    class AppConfig
    {
        public uint WinInput = 15;   // DP (0x0F)
        public uint MacInput = 18;   // HDMI 2 (0x12)
        public string DeviceName = ""; // Auto-detect DDC-capable external monitor
        public string LogPath = "";    // Auto-detect Deskflow log file
        public string MonitorId = "SKG27B6";
        public bool SkipHiddenDesktop = true;
        public bool GuardUU = true;
        public bool HandoffHint = true;
        public bool Enabled = false;
        public string TriggerMode = "click"; // "click" or "hover"
        public bool WinAnyScreen = true;     // true: click anywhere on Win switches back; false: only laptop screen
        public int CooldownMs = 450;

        public string FilePath { get; private set; }

        public static AppConfig Load(string path)
        {
            var cfg = new AppConfig { FilePath = path };
            if (!File.Exists(path))
            {
                cfg.Save();
                return cfg;
            }
            foreach (var rawLine in File.ReadAllLines(path, Encoding.UTF8))
            {
                var line = rawLine.Trim();
                if (string.IsNullOrEmpty(line) || line.StartsWith("#") || line.StartsWith(";") || line.StartsWith("["))
                    continue;
                int eq = line.IndexOf('=');
                if (eq <= 0) continue;
                string key = line.Substring(0, eq).Trim().ToLowerInvariant();
                string val = line.Substring(eq + 1).Trim();
                uint uval;
                int ival;
                bool bval;
                switch (key)
                {
                    case "win_input": if (uint.TryParse(val, out uval)) cfg.WinInput = uval; break;
                    case "mac_input": if (uint.TryParse(val, out uval)) cfg.MacInput = uval; break;
                    case "device_name": cfg.DeviceName = val; break;
                    case "log_path": cfg.LogPath = val; break;
                    case "monitor_id": cfg.MonitorId = val; break;
                    case "handoff_hint": if (bool.TryParse(val, out bval)) cfg.HandoffHint = bval; break;
                    case "guard_uu": if (bool.TryParse(val, out bval)) cfg.GuardUU = bval; break;
                    case "skip_hidden_desktop": if (bool.TryParse(val, out bval)) cfg.SkipHiddenDesktop = bval; break;
                    case "enabled": if (bool.TryParse(val, out bval)) cfg.Enabled = bval; break;
                    case "trigger_mode":
                        val = val.ToLowerInvariant();
                        if (val == "click" || val == "hover") cfg.TriggerMode = val;
                        break;
                    case "win_any_screen": if (bool.TryParse(val, out bval)) cfg.WinAnyScreen = bval; break;
                    case "cooldown_ms": if (int.TryParse(val, out ival) && ival >= 0 && ival <= 5000) cfg.CooldownMs = ival; break;
                }
            }
            return cfg;
        }

        public void Save()
        {
            var sb = new StringBuilder();
            sb.AppendLine("[monitor]");
            sb.AppendLine("# KTC H27D9S VCP 0x60: 15=DP, 17=HDMI1, 18=HDMI2");
            sb.AppendLine("win_input=" + WinInput);
            sb.AppendLine("mac_input=" + MacInput);
            sb.AppendLine("# 留空自动识别支持 DDC/CI 的外接显示器");
            sb.AppendLine("device_name=" + DeviceName);
            sb.AppendLine("monitor_id=" + MonitorId);
            sb.AppendLine();
            sb.AppendLine("[deskflow]");
            sb.AppendLine("# 留空自动查找 Deskflow 日志文件，也可手动填写完整路径");
            sb.AppendLine("log_path=" + LogPath);
            sb.AppendLine();
            sb.AppendLine("[behavior]");
            sb.AppendLine("enabled=" + (Enabled ? "true" : "false"));
            sb.AppendLine("# click = 滑到对应电脑并左键点击才切中屏(推荐); hover = 滑过去立刻切");
            sb.AppendLine("trigger_mode=" + TriggerMode);
            sb.AppendLine("# true = 回到 Windows 后点任意屏幕切回; false = 仅点 Windows 笔记本自带屏时才切回");
            sb.AppendLine("win_any_screen=" + (WinAnyScreen ? "true" : "false"));
            sb.AppendLine("cooldown_ms=" + CooldownMs);
            sb.AppendLine("handoff_hint=" + (HandoffHint ? "true" : "false"));
            sb.AppendLine("guard_uu=" + (GuardUU ? "true" : "false"));
            sb.AppendLine("skip_hidden_desktop=" + (SkipHiddenDesktop ? "true" : "false"));
            File.WriteAllText(FilePath, sb.ToString(), new UTF8Encoding(false));
        }
    }

    static class AppLogger
    {
        private static readonly object _lock = new object();
        private static string _logPath;

        public static void Init(string dir)
        {
            _logPath = Path.Combine(dir, "switch.log");
            try
            {
                if (File.Exists(_logPath) && new FileInfo(_logPath).Length > 512 * 1024)
                {
                    File.WriteAllText(_logPath, "", Encoding.UTF8);
                }
            }
            catch { }
        }

        public static void Log(string msg)
        {
            string line = string.Format("[{0:yyyy-MM-dd HH:mm:ss.fff}] {1}", DateTime.Now, msg);
            lock (_lock)
            {
                try
                {
                    if (!string.IsNullOrEmpty(_logPath))
                        File.AppendAllText(_logPath, line + Environment.NewLine, Encoding.UTF8);
                }
                catch { }
            }
        }

        public static string LogFilePath { get { return _logPath; } }
    }

    // A successful SetVCPFeature only means that the driver accepted the request.
    // Keep all reads and writes on one worker. Never switch an unrelated monitor.
    sealed class DdcController
    {
        private readonly AppConfig _cfg;
        public volatile string LastDetectedDevice;

        public DdcController(AppConfig cfg) { _cfg = cfg; }

        private bool Matches(string device)
        {
            if (!string.IsNullOrEmpty(_cfg.DeviceName) && !string.Equals(_cfg.DeviceName, device, StringComparison.OrdinalIgnoreCase))
                return false;
            if (string.IsNullOrEmpty(_cfg.MonitorId)) return false;
            var d = new Native.DISPLAY_DEVICE();
            d.cb = Marshal.SizeOf(typeof(Native.DISPLAY_DEVICE));
            return Native.EnumDisplayDevices(device, 0, ref d, 0) &&
                   (d.DeviceID ?? "").IndexOf("\\" + _cfg.MonitorId + "\\", StringComparison.OrdinalIgnoreCase) >= 0;
        }

        // Only a single physical display per logical desktop is supported.
        private bool Access(uint? requested, out uint observed, out bool wrote, out int error)
        {
            uint read = 0;
            int err = 0;
            bool success = false, changed = false;
            // A hardware model alone is ambiguous when two identical panels are attached.
            int matches = 0;
            string selected = null;
            Native.EnumDisplayMonitors(IntPtr.Zero, IntPtr.Zero, (IntPtr h, IntPtr dc, ref Native.RECT r, IntPtr data) =>
            {
                var i = new Native.MONITORINFOEX();
                i.cbSize = Marshal.SizeOf(typeof(Native.MONITORINFOEX));
                if (Native.GetMonitorInfo(h, ref i) && Matches(i.szDevice)) { matches++; selected=i.szDevice; }
                return true;
            }, IntPtr.Zero);
            if (matches != 1) { observed=0; wrote=false; error=0; return false; }
            Native.EnumDisplayMonitors(IntPtr.Zero, IntPtr.Zero, (IntPtr mon, IntPtr dc, ref Native.RECT r, IntPtr data) =>
            {
                var info = new Native.MONITORINFOEX();
                info.cbSize = Marshal.SizeOf(typeof(Native.MONITORINFOEX));
                if (!Native.GetMonitorInfo(mon, ref info) || !Matches(info.szDevice) || !string.Equals(selected,info.szDevice,StringComparison.OrdinalIgnoreCase)) return true;
                uint count;
                if (!Native.GetNumberOfPhysicalMonitorsFromHMONITOR(mon, out count) || count != 1) return true;
                var displays = new Native.PHYSICAL_MONITOR[count];
                if (!Native.GetPhysicalMonitorsFromHMONITOR(mon, count, displays)) return true;
                try
                {
                    uint max;
                    var handle = displays[0].hPhysicalMonitor;
                    if (!Native.GetVCPFeatureAndVCPFeatureReply(handle, 0x60, IntPtr.Zero, out read, out max))
                    {
                        err = Marshal.GetLastWin32Error();
                        return true;
                    }
                    LastDetectedDevice = info.szDevice;
                    if (requested.HasValue && read != requested.Value)
                    {
                        if (!Native.SetVCPFeature(handle, 0x60, requested.Value))
                        {
                            err = Marshal.GetLastWin32Error();
                            return false;
                        }
                        changed = true;
                    }
                    success = true;
                    return false;
                }
                finally { Native.DestroyPhysicalMonitors(count, displays); }
            }, IntPtr.Zero);
            observed = read;
            wrote = changed;
            error = err;
            return success;
        }

        public bool Read(out uint input)
        {
            bool wrote;
            int err;
            return Access(null, out input, out wrote, out err);
        }

        public bool Select(uint target, Func<bool> cancel, out string detail)
        {
            detail = "no matching monitor";
            uint before = 0, after = 0;
            string sent = null;
            var sw = Stopwatch.StartNew();
            for (int attempt = 1; attempt <= 3; attempt++)
            {
                if (cancel()) { detail = "superseded"; return false; }
                if(target<1 || target>255){ detail="invalid input";return false; }
                bool wrote;
                int err;
                if (Access(target, out before, out wrote, out err))
                {
                    if (!wrote)
                    {
                        detail = sent == null ? string.Format("device={0} verified={1} already selected, {2}ms", LastDetectedDevice, before, sw.ElapsedMilliseconds)
                              : sent + " verified=" + before + " after " + sw.ElapsedMilliseconds + "ms";
                        return true;
                    }
                    sent = string.Format("device={0} {1} -> {2}, sent in {3}ms, attempt={4}", LastDetectedDevice, before, target, sw.ElapsedMilliseconds, attempt);
                    AppLogger.Log("DDC " + sent);
                    foreach (int wait in new[] { 230, 390, 650, 930, 500 })
                    {
                        if (cancel()) { detail = "superseded"; return false; }
                        Thread.Sleep(wait);
                        if (Read(out after) && after == target)
                        {
                            detail = sent + " verified=" + after + " after " + sw.ElapsedMilliseconds + "ms";
                            return true;
                        }
                    }
                    detail = string.Format("wanted={0}, last read={1}, no confirmation", target, after);
                }
                else detail = "monitor unavailable or DDC failed, error=" + err;
                if (attempt < 3) Thread.Sleep(250 * attempt);
            }
            return false;
        }
    }

    class DeskflowLogWatcher : IDisposable
    {
        private readonly string _configuredPath;
        private readonly Thread _thread;
        private volatile bool _stop;
        private volatile string _activePath;
        private long _offset;
        private DateTime _created;
        private bool? _lastSide;
        private readonly StringBuilder _partial = new StringBuilder();
        private readonly object _readLock = new object();
        private string _localHost = Environment.MachineName;

        private static readonly Regex SwitchRegex = new Regex(
            @"switch from\s+""([^""]+)""\s+to\s+""([^""]+)""",
            RegexOptions.IgnoreCase | RegexOptions.Compiled);

        public event Action<bool, string, bool> ScreenSideChanged; // (isOnRemoteMac, screenName, isInitialHistory)
        public event Action<string> ActiveLogPathChanged;

        public string ActiveLogPath { get { return _activePath; } }

        public DeskflowLogWatcher(string configuredPath)
        {
            _configuredPath = configuredPath;
            _thread = new Thread(RunLoop) { IsBackground = true, Name = "DeskflowLogWatcher" };
        }

        public void Start()
        {
            _thread.Start();
        }

        public void Dispose()
        {
            _stop = true;
            try { _thread.Join(500); } catch { }
        }

        public static string DiscoverDeskflowLogPath(string configuredPath)
        {
            if (!string.IsNullOrWhiteSpace(configuredPath))
            {
                string expanded = Environment.ExpandEnvironmentVariables(configuredPath.Trim());
                if (File.Exists(expanded)) return Path.GetFullPath(expanded);
            }

            // 1. Check Deskflow settings files (Deskflow.conf / Deskflow.ini) for logFilename / logFile
            string appData = Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData);
            string localAppData = Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData);
            string userProfile = Environment.GetFolderPath(Environment.SpecialFolder.UserProfile);
            string programData = Environment.GetFolderPath(Environment.SpecialFolder.CommonApplicationData);

            var confCandidates = new[]
            {
                Path.Combine(appData, "Deskflow", "Deskflow.conf"),
                Path.Combine(localAppData, "Deskflow", "Deskflow.conf"),
                Path.Combine(appData, "Deskflow", "Deskflow.ini"),
                Path.Combine(localAppData, "Deskflow", "Deskflow.ini"),
                Path.Combine(programData, "Deskflow", "Deskflow.conf")
            };

            foreach (var conf in confCandidates)
            {
                try
                {
                    if (!File.Exists(conf)) continue;
                    foreach (var line in File.ReadAllLines(conf, Encoding.UTF8))
                    {
                        var trimmed = line.Trim();
                        if (trimmed.StartsWith("logFile=", StringComparison.OrdinalIgnoreCase) ||
                            trimmed.StartsWith("file=", StringComparison.OrdinalIgnoreCase) ||
                            trimmed.StartsWith("logFilename=", StringComparison.OrdinalIgnoreCase))
                        {
                            string p = trimmed.Substring(trimmed.IndexOf('=') + 1).Trim().Trim('"');
                            p = Environment.ExpandEnvironmentVariables(p);
                            if (!string.IsNullOrEmpty(p) && File.Exists(p))
                                return Path.GetFullPath(p);
                        }
                    }
                }
                catch { }
            }

            // 2. Check common log paths (newest modified first)
            var candidates = new List<string>
            {
                Path.Combine(localAppData, "Deskflow", "deskflow.log"),
                Path.Combine(appData, "Deskflow", "deskflow.log"),
                Path.Combine(userProfile, "deskflow.log"),
                Path.Combine(programData, "Deskflow", "deskflow.log"),
                Path.Combine(localAppData, "Deskflow", "logs", "deskflow.log"),
                Path.Combine(appData, "Deskflow", "logs", "deskflow.log"),
                Path.Combine(AppDomain.CurrentDomain.BaseDirectory, "deskflow.log")
            };

            string best = null;
            DateTime bestTime = DateTime.MinValue;
            foreach (var path in candidates)
            {
                try
                {
                    if (File.Exists(path))
                    {
                        DateTime wt = File.GetLastWriteTimeUtc(path);
                        if (wt > bestTime)
                        {
                            bestTime = wt;
                            best = path;
                        }
                    }
                }
                catch { }
            }
            return string.IsNullOrEmpty(best) ? null : Path.GetFullPath(best);
        }

        public void Refresh()
        {
            lock (_readLock)
            {
                if (_stop || string.IsNullOrEmpty(_activePath)) return;
                try { ReadTail(false); }
                catch (IOException) { _activePath = null; }
                catch (UnauthorizedAccessException) { _activePath = null; }
            }
        }

        private void RunLoop()
        {
            while (!_stop)
            {
                try
                {
                    if (string.IsNullOrEmpty(_activePath))
                    {
                        string found = DiscoverDeskflowLogPath(_configuredPath);
                        if (string.IsNullOrEmpty(found)) { Thread.Sleep(500); continue; }
                        lock (_readLock)
                        {
                            _activePath = found;
                            AppLogger.Log("Deskflow log: " + found);
                            ReadTail(true);
                        }
                        var cb = ActiveLogPathChanged;
                        if (cb != null) cb(found);
                    }
                    else Refresh();
                }
                catch (Exception ex)
                {
                    AppLogger.Log("Log watcher: " + ex.Message);
                    _activePath = null;
                    Thread.Sleep(500);
                }
                Thread.Sleep(25);
            }
        }

        // Process only complete lines. A reconnect, rotation or server restart clears
        // the old remote state. Reading history must never trigger a display change.
        private void ReadTail(bool initial)
        {
            var fi = new FileInfo(_activePath);
            if (!fi.Exists) { _activePath = null; return; }
            if (!initial && fi.CreationTimeUtc == _created && fi.Length == _offset) return;
            using (var fs = new FileStream(_activePath, FileMode.Open, FileAccess.Read, FileShare.ReadWrite | FileShare.Delete))
            {
                if (initial || fi.CreationTimeUtc != _created || fs.Length < _offset)
                {
                    _created = fi.CreationTimeUtc;
                    _offset = Math.Max(0, fs.Length - 262144);
                    _partial.Clear();
                    _lastSide = null;
                    initial = true;
                }
                fs.Position = _offset;
                long end = fs.Length;
                byte[] buf = new byte[Math.Min(16384, Math.Max(1, end - _offset))];
                bool? side = initial ? (bool?)false : null;
                while (fs.Position < end)
                {
                    int n = fs.Read(buf, 0, (int)Math.Min(buf.Length, end - fs.Position));
                    if (n <= 0) break;
                    _offset += n;
                    _partial.Append(Encoding.UTF8.GetString(buf, 0, n));
                    string all = _partial.ToString();
                    int last = all.LastIndexOf('\n');
                    if (last < 0) { if (_partial.Length > 65536) _partial.Clear(); continue; }
                    _partial.Remove(0, last + 1);
                    foreach (var line in all.Substring(0, last).Split('\n'))
                    {
                        bool? parsed = ParseSide(line, _localHost);
                        if (parsed.HasValue) side = parsed;
                    }
                }
                if (side.HasValue && side != _lastSide)
                {
                    _lastSide = side;
                    var cb = ScreenSideChanged;
                    if (cb != null) cb(side.Value, side.Value ? "Mac" : _localHost, initial);
                }
            }
        }

        internal static bool? ParseSide(string line, string local)
        {
            if (line.IndexOf("leaving computer", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("leaving screen", StringComparison.OrdinalIgnoreCase) >= 0) return true;
            if (line.IndexOf("entering computer", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("entering screen", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("stopped server", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("starting server", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("disconnecting client", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("disconnected from server", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("has disconnected", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("INFO: local layouts:", StringComparison.OrdinalIgnoreCase) >= 0 ||
                line.IndexOf("core stopped", StringComparison.OrdinalIgnoreCase) >= 0) return false;
            var m = SwitchRegex.Match(line);
            if (m.Success) return !string.Equals(m.Groups[2].Value.Trim(), local, StringComparison.OrdinalIgnoreCase);
            return null;
        }
    }

    // Only register the mouse usage. Never intercept, suppress or forward input.
    sealed class InputMessageWindow : NativeWindow, IDisposable
    {
        public const int HOTKEY_TO_MAC = 9001;
        public const int HOTKEY_TO_WIN = 9002;
        public const int QUIT = 0x8000 + 382;
        public const string Title = "KtcDeskflowSwitch - input v2";
        public event Action<string> LeftClick;
        public event Action<int> HotkeyPressed;
        public event Action QuitRequested;
        private readonly System.Windows.Forms.Timer _poll;
        private readonly uint _headerSize = (uint)Marshal.SizeOf(typeof(Native.RAWINPUTHEADER));
        private readonly IntPtr _buf = Marshal.AllocHGlobal(256);
        private bool _lastDown, _sawMouse, _sawClick;
        private readonly Stopwatch _elapsed = Stopwatch.StartNew();
        private long _previous = -500;

        public InputMessageWindow()
        {
            CreateHandle(new CreateParams { Caption = Title, Parent = new IntPtr(-3) });
            bool ok = RegisterMouse(false);
            bool mac = Native.RegisterHotKey(Handle, HOTKEY_TO_MAC, Native.MOD_CONTROL | Native.MOD_ALT | Native.MOD_NOREPEAT, (uint)Keys.F11);
            bool win = Native.RegisterHotKey(Handle, HOTKEY_TO_WIN, Native.MOD_CONTROL | Native.MOD_ALT | Native.MOD_NOREPEAT, (uint)Keys.F12);
            _lastDown = (Native.GetAsyncKeyState(1) & 0x8000) != 0;
            _poll = new System.Windows.Forms.Timer { Interval = 15 };
            _poll.Tick += (s, e) =>
            {
                bool down = (Native.GetAsyncKeyState(1) & 0x8000) != 0;
                if (down && !_lastDown) Report("left state");
                _lastDown = down;
            };
            _poll.Start();
            AppLogger.Log(string.Format("Mouse registered={0}, hotkeys F11={1} F12={2}", ok, mac, win));
        }

        private bool RegisterMouse(bool remove)
        {
            var rid = new Native.RAWINPUTDEVICE[1];
            rid[0].usUsagePage = 1;
            rid[0].usUsage = 2;
            rid[0].dwFlags = remove ? Native.RIDEV_REMOVE : Native.RIDEV_INPUTSINK;
            rid[0].hwndTarget = remove ? IntPtr.Zero : Handle;
            return Native.RegisterRawInputDevices(rid, 1, (uint)Marshal.SizeOf(typeof(Native.RAWINPUTDEVICE)));
        }

        private void Report(string source)
        {
            long now = _elapsed.ElapsedMilliseconds;
            if (now - _previous < 45) return;
            _previous = now;
            if (!_sawClick)
            {
                _sawClick = true;
                AppLogger.Log("First left click received via " + source);
            }
            var cb = LeftClick;
            if (cb != null) cb(source);
        }

        protected override void WndProc(ref Message m)
        {
            if (m.Msg == Native.WM_INPUT)
            {
                uint size = 256;
                uint n = Native.GetRawInputData(m.LParam, Native.RID_INPUT, _buf, ref size, _headerSize);
                if (n != uint.MaxValue && n >= _headerSize + 6 && Marshal.ReadInt32(_buf) == Native.RIM_TYPEMOUSE)
                {
                    if (!_sawMouse) { _sawMouse = true; AppLogger.Log("Received first mouse packet"); }
                    if ((Marshal.ReadInt16(_buf, (int)_headerSize + 4) & Native.RI_MOUSE_LEFT_BUTTON_DOWN) != 0) Report("raw mouse");
                }
            }
            else if (m.Msg == Native.WM_HOTKEY)
            {
                var cb = HotkeyPressed;
                if (cb != null) cb(m.WParam.ToInt32());
            }
            else if (m.Msg == QUIT)
            {
                var cb = QuitRequested;
                if (cb != null) cb();
                return;
            }
            base.WndProc(ref m);
        }

        public void Dispose()
        {
            _poll.Dispose();
            RegisterMouse(true);
            Native.UnregisterHotKey(Handle, HOTKEY_TO_MAC);
            Native.UnregisterHotKey(Handle, HOTKEY_TO_WIN);
            DestroyHandle();
            Marshal.FreeHGlobal(_buf);
        }
    }

    // Deskflow switches at the far left edge. UU Remote needs that same
    // physical mouse for its own session. Reserve only the outer edge while
    // UU has focus, and leave any clipping imposed by another app intact.
    sealed class UuGuard : IDisposable
    {
        private readonly System.Windows.Forms.Timer _timer;
        private readonly AppConfig _config;
        private readonly Func<bool> _local;
        private readonly Action _changed;
        private IntPtr _foreground;
        private uint _pid;
        private bool _isViewer, _owns;
        private volatile bool _active;
        private Native.RECT _ourRect;
        private bool _reported;
        private readonly Stopwatch _clock = Stopwatch.StartNew();
        private long _cooloff;
        public void AfterReturn(int duration) { _cooloff = _clock.ElapsedMilliseconds + duration; Refresh(); }
        public bool Active { get { return _active; } }

        public UuGuard(AppConfig config, Func<bool> isLocal, Action changed)
        {
            _config = config; _local = isLocal; _changed = changed;
            _timer = new System.Windows.Forms.Timer { Interval = 30 };
            _timer.Tick += (s, e) => Refresh();
            _timer.Start();
        }

        internal static bool IsViewer(string name)
        {
            return string.Equals(name, "GameViewer", StringComparison.OrdinalIgnoreCase) ||
                   string.Equals(name, "GameViewerPlayer", StringComparison.OrdinalIgnoreCase) ||
                   string.Equals(name, "UURemote", StringComparison.OrdinalIgnoreCase);
        }

        internal static bool Same(Native.RECT a, Native.RECT b)
        {
            return a.Left == b.Left && a.Top == b.Top && a.Right == b.Right && a.Bottom == b.Bottom;
        }

        public void Refresh()
        {
            IntPtr h = Native.GetForegroundWindow();
            uint pid = 0;
            if (h != IntPtr.Zero) Native.GetWindowThreadProcessId(h, out pid);
            if (h != _foreground || pid != _pid)
            {
                _foreground = h; _pid = pid; _isViewer = false;
                if (pid != 0)
                {
                    try { using (var p = Process.GetProcessById((int)pid)) _isViewer = IsViewer(p.ProcessName); }
                    catch (Exception) { _isViewer = false; }
                }
            }
            bool active = _config.GuardUU && _isViewer && _local();
            bool pauseEdge = active || (_config.Enabled && _local() && _clock.ElapsedMilliseconds < _cooloff);
            if (!pauseEdge) Release();
            if (_active != active)
            {
                _active = active;
                _reported = false;
                AppLogger.Log(active ? "UU foreground: edge guard on" : "UU background: edge guard off");
                _changed();
            }
            if (!pauseEdge) return;
            Native.RECT actual;
            if (!Native.GetClipCursor(out actual)) return;
            if (_owns && Same(actual, _ourRect)) return;
            _owns = false;
            Rectangle all = SystemInformation.VirtualScreen;
            if (actual.Left != all.Left || actual.Right != all.Right || actual.Top != all.Top || actual.Bottom != all.Bottom)
                return;
            if (all.Width < 32 || Native.GetForegroundWindow() != h) return;
            actual.Left += 8;
            if (Native.ClipCursor(ref actual))
            {
                _ourRect = actual;
                _owns = true;
            }
            else if (!_reported)
            {
                _reported = true;
                AppLogger.Log("UU edge guard could not claim desktop edge, err=" + Marshal.GetLastWin32Error());
            }
        }

        private void Release()
        {
            if (!_owns) return;
            Native.RECT actual;
            if (Native.GetClipCursor(out actual) && Same(actual, _ourRect))
                Native.ClearClip(IntPtr.Zero);
            _owns = false;
        }

        public void Dispose()
        {
            _timer.Dispose();
            Release();
        }
    }

    static class LinkProcess
    {
        static string Folder { get { return Path.Combine(AppDomain.CurrentDomain.BaseDirectory, "Bluetooth"); } }
        static string Executable { get { return Path.Combine(Folder, "KtcDirect.exe"); } }
        static string StopFile { get { return Path.Combine(Folder, "direct.stop"); } }
        public static bool Installed
        {
            get
            {
                return File.Exists(Executable) && File.Exists(Path.Combine(Folder, "direct.enabled"))
                    && File.Exists(Path.Combine(Folder, "pair.conf"));
            }
        }

        private static Process Running()
        {
            foreach (var p in Process.GetProcessesByName("KtcDirect"))
            {
                try
                {
                    if (string.Equals(p.MainModule.FileName, Executable, StringComparison.OrdinalIgnoreCase)) return p;
                }
                catch (System.ComponentModel.Win32Exception) { }
                catch (InvalidOperationException) { }
                p.Dispose();
            }
            return null;
        }

        public static void Start()
        {
            if (!Installed) return;
            try
            {
                using (var p = Running()) { if (p != null) return; }
                if (File.Exists(StopFile)) File.Delete(StopFile);
                using (var p = Process.Start(new ProcessStartInfo(Executable)
                {
                    WorkingDirectory = Folder, UseShellExecute = false, CreateNoWindow = true, WindowStyle = ProcessWindowStyle.Hidden
                })) { AppLogger.Log("Started Bluetooth helper pid=" + p.Id); }
            }
            catch (Exception ex) { AppLogger.Log("Bluetooth startup: " + ex.Message); }
        }

        public static bool Stop()
        {
            try
            {
                using (var p = Running())
                {
                    if (p == null) return true;
                    File.WriteAllText(StopFile, "stop");
                    if (p.WaitForExit(2800)) { File.Delete(StopFile); return true; }
                    AppLogger.Log("Bluetooth helper is finishing its current connection");
                }
            }
            catch (Exception ex) { AppLogger.Log("Bluetooth shutdown: " + ex.Message); }
            return false;
        }

        public static string Status()
        {
            try
            {
                var net = System.Net.NetworkInformation.IPGlobalProperties.GetIPGlobalProperties();
                foreach (var tcp in net.GetActiveTcpConnections())
                    if (tcp.LocalEndPoint.Port == 24800 && tcp.State == System.Net.NetworkInformation.TcpState.Established)
                        return System.Net.IPAddress.IsLoopback(tcp.RemoteEndPoint.Address)
                            ? "Deskflow 已连接 · 蓝牙直连" : "Deskflow 已连接 · 网络";
            }
            catch (Exception) { }
            return "等待 Deskflow 连接";
        }
    }

    // A passive cue on the still-visible Windows input. No hit area is used:
    // Deskflow's local/remote state alone chooses which side receives a click.
    sealed class HandoffHint : Form
    {
        private readonly System.Windows.Forms.Timer _timer = new System.Windows.Forms.Timer();
        private readonly Font _type = new Font("Microsoft YaHei UI", 14, FontStyle.Regular, GraphicsUnit.Pixel);
        private readonly Func<bool> _pending;
        private readonly Func<string> _device;
        private bool _show;

        public HandoffHint(Func<bool> pending, Func<string> device)
        {
            _pending = pending; _device = device;
            FormBorderStyle = FormBorderStyle.None;
            StartPosition = FormStartPosition.Manual;
            ShowInTaskbar = false;
            TopMost = true; DoubleBuffered = true;
            AutoScaleMode = AutoScaleMode.None;
            BackColor = Color.FromArgb(33, 38, 53);
            Opacity = 0.95;
            Size = new Size(246, 42);
            using (var shape = new GraphicsPath())
            {
                shape.AddArc(0, 0, 42, 42, 90, 180);
                shape.AddArc(204, 0, 42, 42, 270, 180);
                shape.CloseFigure();
                Region = new Region(shape);
            }
            _timer.Tick += (s, e) =>
            {
                _timer.Stop();
                if (!_show || !_pending()) { Hide(); return; }
                _show = false;
                foreach (var screen in Screen.AllScreens)
                {
                    if (!string.Equals(screen.DeviceName, _device(), StringComparison.OrdinalIgnoreCase)) continue;
                    var r = screen.WorkingArea;
                    Location = new Point(r.Left + (r.Width - Width) / 2, r.Top + 32);
                    Show();
                    _timer.Interval = 2600;
                    _timer.Start();
                    break;
                }
            };
        }

        protected override bool ShowWithoutActivation { get { return true; } }
        protected override CreateParams CreateParams
        {
            get
            {
                var p = base.CreateParams;
                p.ExStyle |= 0x08000000 | 0x80 | 0x20;
                return p;
            }
        }

        protected override void WndProc(ref Message m)
        {
            if (m.Msg == 0x84) { m.Result = new IntPtr(-1); return; }
            base.WndProc(ref m);
        }
        protected override void OnPaint(PaintEventArgs e)
        {
            e.Graphics.SmoothingMode = SmoothingMode.AntiAlias;
            using (var dot = new SolidBrush(Color.FromArgb(104, 224, 192))) e.Graphics.FillEllipse(dot, 19, 17, 8, 8);
            TextRenderer.DrawText(e.Graphics, "已到 Mac  ·  左键切换中屏", _type, new Rectangle(34,0,200,42), Color.White,
                TextFormatFlags.VerticalCenter | TextFormatFlags.HorizontalCenter | TextFormatFlags.SingleLine);
        }
        public void Arm()
        {
            Cancel();
            _show = true; _timer.Interval = 100; _timer.Start();
        }
        public void Cancel() { _timer.Stop(); _show = false; if (Visible) Hide(); }
        protected override void Dispose(bool disposing)
        {
            if (disposing) { _timer.Dispose(); _type.Dispose(); }
            base.Dispose(disposing);
        }
    }

    class TrayApp : ApplicationContext
    {
        private readonly AppConfig _cfg;
        private readonly DdcController _ddc;
        private readonly DeskflowLogWatcher _watcher;
        private readonly InputMessageWindow _msgWin;
        private readonly Control _uiInvoker;
        private readonly NotifyIcon _tray;
        private readonly UuGuard _guard;
        private readonly HandoffHint _hint;
        private bool _exitLink;
        private DesktopCore _desktopCore;
        private readonly RemoteSessionProbe _remoteProbe = new RemoteSessionProbe();
        private readonly SessionGate _gate = new SessionGate();
        private readonly System.Windows.Forms.Timer _sessionTimer = new System.Windows.Forms.Timer { Interval = 1 };
        private volatile bool _remotePaused = true;
        private bool _stopped, _closing, _checking, _probeFailed, _watcherStarted;

        private readonly ToolStripMenuItem _miStatus;
        private readonly ToolStripMenuItem _miLogStatus;
        private readonly ToolStripMenuItem _miEnabled;
        private readonly ToolStripMenuItem _miModeClick;
        private readonly ToolStripMenuItem _miModeHover;
        private readonly ToolStripMenuItem _miWinAny;

        private readonly object _stateLock = new object();
        private volatile bool _cursorOnMac = false;
        private volatile uint _currentInput;
        private bool _needsCheck = true;
        private readonly Stopwatch _clock = Stopwatch.StartNew();
        private long _lastRead = -30000;
        private long _lastSwitch = -30000;
        private uint? _inFlight;

        // Single worker signaling for DDC switching
        private readonly AutoResetEvent _workEvent = new AutoResetEvent(false);
        private readonly Thread _workerThread;
        private volatile bool _stopWorker;
        private uint? _pendingTarget;
        private bool _pendingForce;
        private string _pendingReason;

        private Icon _iconWin;
        private Icon _iconMac;
        private Icon _iconPaused;

        public TrayApp(AppConfig cfg)
        {
            _cfg = cfg;
            _ddc = new DdcController(cfg);
            _uiInvoker = new Control();
            var unusedHandle = _uiInvoker.Handle;

            _iconWin = CreateBadgeIcon("W", Color.FromArgb(0, 120, 215));
            _iconMac = CreateBadgeIcon("M", Color.FromArgb(124, 58, 237));
            _iconPaused = CreateBadgeIcon("P", Color.FromArgb(110, 110, 110));

            _miStatus = new ToolStripMenuItem("状态: 初始化中...") { Enabled = false };
            _miLogStatus = new ToolStripMenuItem("Deskflow 日志: 等待检测...") { Enabled = false };

            _miEnabled = new ToolStripMenuItem("启用自动切换联动") { Checked = _cfg.Enabled, CheckOnClick = true };
            _miEnabled.Click += (s, e) =>
            {
                _cfg.Enabled = _miEnabled.Checked;
                if (!_cfg.Enabled) _hint.Cancel();
                _cfg.Save();
                AppLogger.Log("Auto-switch enabled=" + _cfg.Enabled);
                UpdateTrayUi();
            };

            _miModeClick = new ToolStripMenuItem("触发方式: 滑过去 + 左键点击才切 (防误触)") { Checked = (_cfg.TriggerMode == "click") };
            _miModeHover = new ToolStripMenuItem("触发方式: 鼠标滑过去立刻自动切") { Checked = (_cfg.TriggerMode == "hover") };
            _miModeClick.Click += (s, e) => SetTriggerMode("click");
            _miModeHover.Click += (s, e) => SetTriggerMode("hover");

            _miWinAny = new ToolStripMenuItem("切回 Win: 点击 Win 任意屏均可 (取消=仅点 Win 笔记本屏)")
            {
                Checked = _cfg.WinAnyScreen,
                CheckOnClick = true
            };
            _miWinAny.Click += (s, e) =>
            {
                _cfg.WinAnyScreen = _miWinAny.Checked;
                _cfg.Save();
                AppLogger.Log("win_any_screen=" + _cfg.WinAnyScreen);
            };

            var miSwitchWin = new ToolStripMenuItem("立即切到 Windows (DP)  [Ctrl+Alt+F12]");
            miSwitchWin.Click += (s, e) => EnqueueSwitch(_cfg.WinInput, true, "Tray menu -> Win");

            var miSwitchMac = new ToolStripMenuItem("立即切到 Mac (HDMI 2)  [Ctrl+Alt+F11]");
            miSwitchMac.Click += (s, e) => EnqueueSwitch(_cfg.MacInput, true, "Tray menu -> Mac");

            var miOpenConfig = new ToolStripMenuItem("打开配置文件 (config.ini)");
            miOpenConfig.Click += (s, e) => { try { Process.Start("notepad.exe", _cfg.FilePath); } catch { } };

            var miOpenLog = new ToolStripMenuItem("打开运行日志 (switch.log)");
            miOpenLog.Click += (s, e) => { try { Process.Start("notepad.exe", AppLogger.LogFilePath); } catch { } };

            var miExit = new ToolStripMenuItem(DesktopCore.Enabled ? "退出切屏、蓝牙和共享键鼠" : "退出切屏和蓝牙直连");
            miExit.Click += (s, e) => { _exitLink = true; ExitThread(); };
            var miConnection = new ToolStripMenuItem("Deskflow") { Enabled = false };

            var menu = new ContextMenuStrip();
            menu.Items.Add(_miStatus);
            menu.Items.Add(_miLogStatus);
            menu.Items.Add(miConnection);
            var miDesktop = new ToolStripMenuItem("Deskflow") { Enabled = false };
            if (DesktopCore.Enabled) menu.Items.Add(miDesktop);
            menu.Opening += (s,e) =>
            {
                miConnection.Text = _remotePaused ? "远程保护 · 暂停跨机切换" : LinkProcess.Status();
                miDesktop.Text = _desktopCore != null ? _desktopCore.Status :
                    (_stopped ? "键鼠共享已暂停，断开后自动恢复" : "正在检查键鼠共享状态");
            };
            menu.Items.Add(new ToolStripSeparator());
            menu.Items.Add(miSwitchWin);
            menu.Items.Add(miSwitchMac);
            menu.Items.Add(new ToolStripSeparator());
            menu.Items.Add(_miEnabled);
            menu.Items.Add(_miModeClick);
            menu.Items.Add(_miModeHover);
            menu.Items.Add(_miWinAny);
            var guard = new ToolStripMenuItem("UU 远程在前台时暂停左缘跨机") { Checked = _cfg.GuardUU, CheckOnClick = true };
            guard.Click += (s, e) =>
            {
                _cfg.GuardUU = guard.Checked;
                _guard.Refresh();
                _cfg.Save();
            };
            menu.Items.Add(guard);
            var cue = new ToolStripMenuItem("跨到 Mac 后提示左键切屏") { Checked = _cfg.HandoffHint, CheckOnClick = true };
            cue.Click += (s, e) =>
            {
                _cfg.HandoffHint = cue.Checked;
                if (!cue.Checked) _hint.Cancel();
                _cfg.Save();
            };
            menu.Items.Add(cue);
            if (LinkProcess.Installed)
            {
                var start = new ToolStripMenuItem("启动蓝牙直连");
                menu.Opening += (s,e) => start.Enabled = !_remotePaused;
                start.Click += (s,e) => { if (!_remotePaused) LinkProcess.Start(); };
                menu.Items.Add(start);
            }
            menu.Items.Add(new ToolStripSeparator());
            menu.Items.Add(miOpenConfig);
            menu.Items.Add(miOpenLog);
            menu.Items.Add(miExit);

            _tray = new NotifyIcon
            {
                Icon = _iconWin,
                Visible = true,
                ContextMenuStrip = menu,
                Text = "KTC Deskflow Switch"
            };
            _tray.DoubleClick += (s, e) =>
            {
                uint target = (_currentInput == _cfg.MacInput) ? _cfg.WinInput : _cfg.MacInput;
                EnqueueSwitch(target, true, "Tray double-click toggle");
            };

            _workerThread = new Thread(WorkerLoop) { IsBackground = true, Name = "DdcWorker" };


            _msgWin = new InputMessageWindow();
            _msgWin.LeftClick += OnPhysicalLeftClick;
            _msgWin.QuitRequested += () => _uiInvoker.BeginInvoke((Action)ExitThread);
            _msgWin.HotkeyPressed += OnHotkeyPressed;

            _watcher = new DeskflowLogWatcher(_cfg.LogPath);
            _watcher.ScreenSideChanged += OnDeskflowSideChanged;
            _watcher.ActiveLogPathChanged += (p) => SafeUpdateTrayUi();
            _guard = new UuGuard(cfg, () => !_remotePaused && !_cursorOnMac, SafeUpdateTrayUi);
            _hint = new HandoffHint(() => !_remotePaused && _cursorOnMac && _currentInput == _cfg.WinInput && _cfg.HandoffHint
                && _cfg.Enabled && _cfg.TriggerMode == "click", () => _ddc.LastDetectedDevice);
            _workerThread.Start();
            // Probe before starting anything, including on an upgrade inside a live session.
            _sessionTimer.Tick += CheckRemote;
            _sessionTimer.Start();

            UpdateTrayUi();
        }

        private async void CheckRemote(object sender, EventArgs args)
        {
            _sessionTimer.Stop();
            _checking = true;
            try
            {
                string reason = null;
                bool? connected = null;
                try
                {
                    reason = await Task.Run(() => _remoteProbe.Read());
                    connected = reason != null;
                    if (_probeFailed) AppLogger.Log("Remote session probe recovered");
                    _probeFailed = false;
                }
                catch (Exception ex)
                {
                    if (!_probeFailed) AppLogger.Log("Remote session probe: " + ex.Message);
                    _probeFailed = true;
                }
                if (_closing) return;
                bool pause = _gate.Update(connected, _clock.ElapsedMilliseconds);
                if (pause && !_stopped)
                {
                    lock (_stateLock)
                    {
                        _remotePaused = true;
                        _cursorOnMac = false;
                        _needsCheck = true;
                        if (!_pendingForce) _pendingTarget = null;
                    }
                    _hint.Cancel();
                    _guard.Refresh();
                    // Disable the crash/reconnect watchdog before stopping its core.
                    if (_desktopCore != null) { _desktopCore.Dispose(); _desktopCore = null; }
                    AppLogger.Log("Suspending sharing: " + (reason ?? "checking remote session"));
                    SafeUpdateTrayUi();
                    _stopped = await Task.Run(() =>
                    {
                        bool coreStopped = DesktopCore.StopOwned();
                        bool linkStopped = LinkProcess.Stop();
                        return coreStopped && linkStopped;
                    });
                    AppLogger.Log(_stopped ? "Remote guard: sharing paused" : "Remote guard: retrying pause");
                    SafeUpdateTrayUi();
                }
                else if (!pause && _remotePaused)
                {
                    AppLogger.Log("Remote guard: local session, starting sharing");
                    _desktopCore = new DesktopCore(() => !_remotePaused && !_cursorOnMac &&
                        _currentInput == _cfg.WinInput && !_guard.Active);
                    LinkProcess.Start();
                    _stopped = false;
                    _remotePaused = false;
                    if (!_watcherStarted) { _watcher.Start(); _watcherStarted = true; }
                    SafeUpdateTrayUi();
                }
            }
            catch (Exception ex) { AppLogger.Log("Remote guard: " + ex.Message); }
            finally
            {
                _checking = false;
                if (_closing) _remoteProbe.Dispose();
                else
                {
                    _sessionTimer.Interval = _remotePaused && !_stopped ? 2000 : 500;
                    _sessionTimer.Start();
                }
            }
        }

        private void SetTriggerMode(string mode)
        {
            _cfg.TriggerMode = mode;
            _miModeClick.Checked = (mode == "click");
            _miModeHover.Checked = (mode == "hover");
            _cfg.Save();
            AppLogger.Log("trigger_mode=" + mode);
        }

        private void OnDeskflowSideChanged(bool isOnMac, string screenName, bool initial)
        {
            bool changed;
            lock (_stateLock)
            {
                if (_remotePaused) return;
                changed = _cursorOnMac != isOnMac;
                _cursorOnMac = isOnMac;
                if (changed || initial) _needsCheck = true;
            }
            if (!changed && !initial) return;
            AppLogger.Log("Deskflow -> " + (isOnMac ? "Mac" : "Windows") + (initial ? " (initial)" : ""));
            if (!initial && _cfg.Enabled)
            {
                if (_cfg.TriggerMode == "hover")
                    EnqueueSwitch(isOnMac ? _cfg.MacInput : _cfg.WinInput, false, "Hover");
                else
                {
                    _uiInvoker.BeginInvoke((Action)delegate
                    {
                        if (_remotePaused || _cursorOnMac != isOnMac) return;
                        if (isOnMac)
                        {
                            if (_cfg.HandoffHint && _currentInput == _cfg.WinInput) _hint.Arm();
                        }
                        else
                        {
                            _hint.Cancel();
                            if (_currentInput == _cfg.MacInput)
                            {
                                _guard.AfterReturn(340);
                                if (_cfg.SkipHiddenDesktop) LandOnLaptop();
                            }
                        }
                    });
                }
            }
            SafeUpdateTrayUi();
        }

        // Deskflow returns at the left edge of the Windows desktop. While HDMI
        // is selected that part is invisible. Land just inside the laptop instead.
        private void LandOnLaptop()
        {
            if (!_cfg.Enabled || _cursorOnMac || _currentInput != _cfg.MacInput) return;
            string external = _ddc.LastDetectedDevice;
            if (external == null || Screen.AllScreens.Length != 2) return;
            Point current = Cursor.Position;
            var source = Screen.FromPoint(current);
            if (!string.Equals(source.DeviceName, external, StringComparison.OrdinalIgnoreCase)) return;
            foreach (var laptop in Screen.AllScreens)
            {
                if (laptop.DeviceName == source.DeviceName || laptop.Bounds.Left < source.Bounds.Right) continue;
                int y = laptop.Bounds.Top + Math.Max(8, Math.Min(laptop.Bounds.Height - 9,
                    (current.Y - source.Bounds.Top) * laptop.Bounds.Height / Math.Max(1, source.Bounds.Height)));
                if (Native.SetCursorPos(laptop.Bounds.Left + 36, y)) AppLogger.Log("Landed on Windows laptop");
            }
        }

        private void OnPhysicalLeftClick(string source)
        {
            if (_remotePaused || !_cfg.Enabled || _cfg.TriggerMode != "click") return;
            if (_guard != null && _guard.Active && _currentInput == _cfg.WinInput) return;
            // Do not infer the destination from the API that saw the mouse. Both
            // sides use the same USB receiver. Read through any pending handoff.
            _watcher.Refresh();
            bool mac = _cursorOnMac;
            if (!mac && !_cfg.WinAnyScreen && !IsCursorOnNonExternalScreen()) return;
            uint target = mac ? _cfg.MacInput : _cfg.WinInput;
            lock (_stateLock)
            {
                if (_pendingTarget == target || (!_pendingTarget.HasValue && _inFlight == target)) return;
                if (!_needsCheck && !_pendingTarget.HasValue && !_inFlight.HasValue &&
                    _currentInput == target && _clock.ElapsedMilliseconds - _lastRead < 15000) return;
                _needsCheck = false;
            }
            _hint.Cancel();
            if (!mac && _currentInput == _cfg.MacInput) _guard.AfterReturn(950);
            EnqueueSwitch(target, false, "Click " + (mac ? "Mac" : "Windows") + " (" + source + ")");
        }

        private bool IsCursorOnNonExternalScreen()
        {
            try
            {
                Native.POINT pt;
                if (!Native.GetCursorPos(out pt)) return true;
                IntPtr hMon = Native.MonitorFromPoint(pt, Native.MONITOR_DEFAULTTONEAREST);
                var mi = new Native.MONITORINFOEX();
                mi.cbSize = Marshal.SizeOf(typeof(Native.MONITORINFOEX));
                if (!Native.GetMonitorInfo(hMon, ref mi)) return true;

                string extDev = !string.IsNullOrEmpty(_cfg.DeviceName) ? _cfg.DeviceName : _ddc.LastDetectedDevice;
                if (string.IsNullOrEmpty(extDev)) return true;
                return !string.Equals(mi.szDevice, extDev, StringComparison.OrdinalIgnoreCase);
            }
            catch
            {
                return true;
            }
        }

        private void OnHotkeyPressed(int id)
        {
            if (id == InputMessageWindow.HOTKEY_TO_MAC)
            {
                EnqueueSwitch(_cfg.MacInput, true, "Hotkey Ctrl+Alt+F11 -> Mac");
            }
            else if (id == InputMessageWindow.HOTKEY_TO_WIN)
            {
                EnqueueSwitch(_cfg.WinInput, true, "Hotkey Ctrl+Alt+F12 -> Win");
            }
        }

        private void EnqueueSwitch(uint targetInput, bool force, string reason)
        {
            lock (_stateLock)
            {
                if (_remotePaused && !force) return;
                _pendingTarget = targetInput;
                _pendingForce = force;
                _pendingReason = reason;
            }
            _workEvent.Set();
        }

        private void WorkerLoop()
        {
            uint initial;
            if (_ddc.Read(out initial))
            {
                _currentInput = initial;
                AppLogger.Log("Initial DDC: device=" + _ddc.LastDetectedDevice + " input=" + initial);
            }
            else AppLogger.Log("Initial DDC read failed; will retry on demand");
            SafeUpdateTrayUi();
            while (!_stopWorker)
            {
                _workEvent.WaitOne();
                if (_stopWorker) break;
                uint target;
                bool force;
                string reason;
                lock (_stateLock)
                {
                    if (!_pendingTarget.HasValue) continue;
                    target = _pendingTarget.Value;
                    force = _pendingForce;
                    reason = _pendingReason;
                    _inFlight = target;
                    _pendingTarget = null;
                }
                // Keep the most recent intent, including a return requested
                // while the monitor is still settling on the previous input.
                Func<bool> canceled = delegate
                {
                    lock (_stateLock) return _stopWorker || (_pendingTarget.HasValue && _pendingTarget != target) ||
                        (!force && (_remotePaused || !_cfg.Enabled));
                };
                try
                {
                    while (_clock.ElapsedMilliseconds - _lastSwitch < _cfg.CooldownMs && !canceled())
                        Thread.Sleep(15);
                    string detail;
                    bool ok = _ddc.Select(target, canceled, out detail);
                    lock (_stateLock)
                    {
                        if (ok)
                        {
                            _currentInput = target;
                            _lastRead = _clock.ElapsedMilliseconds;
                            if (!detail.Contains("already selected")) _lastSwitch = _lastRead;
                        }
                        else { _needsCheck = true; _currentInput = 0; }
                    }
                    if (!ok || force || !detail.Contains("already selected"))
                        AppLogger.Log("[" + reason + "] target=" + target + " " + detail);
                }
                catch (Exception ex) { lock (_stateLock) _needsCheck = true; AppLogger.Log("DDC error: " + ex.Message); }
                finally
                {
                    lock (_stateLock) _inFlight = null;
                    SafeUpdateTrayUi();
                }
            }
        }

        private void SafeUpdateTrayUi()
        {
            try
            {
                if (_uiInvoker != null && !_uiInvoker.IsDisposed && _uiInvoker.IsHandleCreated)
                {
                    if (_uiInvoker.InvokeRequired)
                        _uiInvoker.BeginInvoke((Action)UpdateTrayUi);
                    else
                        UpdateTrayUi();
                }
            }
            catch { }
        }

        private void UpdateTrayUi()
        {
            string inputLabel = _currentInput == _cfg.WinInput ? "Windows (DP)"
                              : _currentInput == _cfg.MacInput ? "Mac (HDMI 2)"
                              : ("Input " + _currentInput);
            string sideLabel = _cursorOnMac ? "Mac" : "Windows";

            _miStatus.Text = string.Format("光标: {0} | KTC中屏: {1}", sideLabel, inputLabel) +
                (_remotePaused ? " | 远程保护" : _guard != null && _guard.Active ? " | UU 远程优先" : "");

            string logPath = _watcher != null ? _watcher.ActiveLogPath : null;
            _miLogStatus.Text = _remotePaused ? (DesktopCore.Enabled ? "断开远程连接后自动恢复共享" : "独立运行的 Deskflow 服务仍可共享键鼠") :
                string.IsNullOrEmpty(logPath) ? "Deskflow 日志未连接" : "Deskflow 日志已连接";

            if (_remotePaused || !_cfg.Enabled)
                _tray.Icon = _iconPaused;
            else if (_currentInput == _cfg.MacInput)
                _tray.Icon = _iconMac;
            else
                _tray.Icon = _iconWin;

            string tip = _remotePaused ? (_stopped ? (DesktopCore.Enabled ? "KTC · 远程保护 · 键鼠共享已暂停" : "KTC · 远程保护 · 自动切屏已暂停") : "KTC · 正在检查键鼠共享状态")
                                       : "KTC · 控制 " + sideLabel + " · 显示 " + inputLabel;
            if (tip.Length > 63) tip = tip.Substring(0, 63);
            _tray.Text = tip;
        }

        private static Icon CreateBadgeIcon(string letter, Color bg)
        {
            using (var bmp = new Bitmap(32, 32))
            using (var g = Graphics.FromImage(bmp))
            {
                g.SmoothingMode = SmoothingMode.AntiAlias;
                g.Clear(Color.Transparent);
                using (var brush = new SolidBrush(bg))
                {
                    g.FillEllipse(brush, 1, 1, 30, 30);
                }
                using (var font = new Font("Segoe UI", 16f, FontStyle.Bold, GraphicsUnit.Pixel))
                using (var sf = new StringFormat { Alignment = StringAlignment.Center, LineAlignment = StringAlignment.Center })
                {
                    g.DrawString(letter, font, Brushes.White, new RectangleF(0, 1, 32, 31), sf);
                }
                IntPtr hIcon = bmp.GetHicon();
                try
                {
                    using (var temp = Icon.FromHandle(hIcon))
                    {
                        return (Icon)temp.Clone();
                    }
                }
                finally
                {
                    Native.DestroyIcon(hIcon);
                }
            }
        }

        protected override void ExitThreadCore()
        {
            _closing = true;
            _sessionTimer.Dispose();
            if (!_checking) _remoteProbe.Dispose();
            if (_guard != null) _guard.Dispose();
            if (_hint != null) _hint.Dispose();
            _stopWorker = true;
            _workEvent.Set();
            try { _watcher.Dispose(); } catch { }
            try { _workerThread.Join(1100); } catch { }
            try { _msgWin.Dispose(); } catch { }
            try { _tray.Visible = false; _tray.Dispose(); } catch { }
            try { _uiInvoker.Dispose(); } catch { }
            try { _iconWin.Dispose(); _iconMac.Dispose(); _iconPaused.Dispose(); } catch { }
            if (_desktopCore != null) _desktopCore.Dispose();
            if (_exitLink)
            {
                LinkProcess.Stop();
                DesktopCore.StopOwned();
            }
            base.ExitThreadCore();
        }
    }

    public static class Program
    {
        [STAThread]
        static int Main(string[] args)
        {
            string dir = AppDomain.CurrentDomain.BaseDirectory;
            if (args.Length == 0)
            {
                string installed = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),
                    "KtcDeskflowSwitch", "KtcDeskflowSwitch.exe");
                if (File.Exists(installed) && !string.Equals(installed, Application.ExecutablePath, StringComparison.OrdinalIgnoreCase))
                {
                    using (Process.Start(new ProcessStartInfo(installed) { UseShellExecute = false, WorkingDirectory = Path.GetDirectoryName(installed) })) { }
                    return 0;
                }
                return RunTray(dir);
            }
            AppLogger.Init(dir);
            var cfg = AppConfig.Load(Path.Combine(dir, "config.ini"));
            var ddc = new DdcController(cfg);
            string cmd = args[0].Trim().ToLowerInvariant();
            if (cmd == "--stop-core") return DesktopCore.StopOwned() ? 0 : 1;
            if (cmd == "--shutdown")
            {
                int status = Main(new[] { "--quit" });
                if (status != 0) return status;
                LinkProcess.Stop();
                return DesktopCore.StopOwned() ? 0 : 1;
            }
            if (cmd == "--stop-link") { LinkProcess.Stop(); return 0; }
            if (cmd == "--quit")
            {
                IntPtr w = Native.FindWindowEx(new IntPtr(-3), IntPtr.Zero, null, InputMessageWindow.Title);
                if (w == IntPtr.Zero) return 0;
                if (!Native.PostMessage(w, InputMessageWindow.QUIT, IntPtr.Zero, IntPtr.Zero)) return 1;
                for (int i = 0; i < 80; i++)
                {
                    Thread.Sleep(50);
                    if (Native.FindWindowEx(new IntPtr(-3), IntPtr.Zero, null, InputMessageWindow.Title) != w) return 0;
                }
                return 1;
            }
            if (cmd == "--probe")
            {
                uint cur;
                bool ok = ddc.Read(out cur);
                AppLogger.Log("Probe: ok=" + ok + " device=" + (ddc.LastDetectedDevice ?? "(none)") + " input=" + cur);
                return ok ? 0 : 1;
            }
            if (cmd == "--mac" || cmd == "--win")
            {
                string detail;
                bool ok = ddc.Select(cmd == "--win" ? cfg.WinInput : cfg.MacInput, () => false, out detail);
                AppLogger.Log("CLI " + cmd + " " + detail);
                return ok ? 0 : 1;
            }
            return 2;
        }

        private static int RunTray(string dir)
        {
            AppLogger.Init(dir);
            bool created;
            using (var guard = new Mutex(true, @"Local\KtcDeskflowSwitch_SingleInstance", out created))
            {
                if (!created) return 0;
                try
                {
                    Native.SetThreadDpiAwarenessContext(new IntPtr(-4));
                    string configPath = Path.Combine(dir, "config.ini");
                    var cfg = AppConfig.Load(configPath);
                    Application.EnableVisualStyles();
                    Application.SetCompatibleTextRenderingDefault(false);
                    AppLogger.Log("=== KTC tray v2.6 pid=" + Process.GetCurrentProcess().Id + " mode=" + cfg.TriggerMode + " ===");
                    Application.Run(new TrayApp(cfg));
                    AppLogger.Log("KTC tray stopped");
                    return 0;
                }
                catch (Exception ex) { AppLogger.Log("Startup failure: " + ex); return 1; }
            }
        }
    }
}
