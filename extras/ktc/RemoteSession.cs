using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Runtime.InteropServices;
using System.Windows.Forms;

namespace KtcDeskflowSwitch
{
    // The first positive sample wins. A missing or failed sample must never
    // release a paused session during a reconnect or a display change.
    internal sealed class SessionGate
    {
        internal const int ResumeDelayMs = 5000;
        long _clearSince = -1;
        internal bool? Paused { get; private set; }

        internal bool Update(bool? connected, long now)
        {
            if (connected != false)
            {
                _clearSince = -1;
                if (connected == true || !Paused.HasValue) Paused = true;
            }
            else if (Paused == true)
            {
                if (_clearSince < 0) _clearSince = now;
                if (now - _clearSince >= ResumeDelayMs) Paused = false;
            }
            else Paused = false;
            return Paused.Value;
        }
    }

    internal sealed class RemoteSessionProbe : IDisposable
    {
        static readonly string DisplayCache = Path.Combine(
            Environment.GetFolderPath(Environment.SpecialFolder.CommonApplicationData),
            "Netease", "GameViewer", "cache_setting.ini");
        readonly Stopwatch _hostsAge = new Stopwatch();
        readonly HashSet<int> _hosts = new HashSet<int>();
        readonly int _session;
        readonly DateTime _boot = DateTime.UtcNow.AddMilliseconds(-(double)GetTickCount64());
        readonly NvEncoders _nv = new NvEncoders();

        [DllImport("kernel32.dll")] static extern ulong GetTickCount64();

        internal RemoteSessionProbe()
        {
            using (var self = Process.GetCurrentProcess()) _session = self.SessionId;
        }

        // Enumerating all processes repeatedly is expensive on a busy machine.
        // Recheck immediately when an encoder appears with a new PID.
        void RefreshHosts()
        {
            _hosts.Clear();
            foreach (var p in Process.GetProcessesByName("GameViewerServer"))
            using (p)
            {
                try { if (p.SessionId == _session) _hosts.Add(p.Id); }
                catch (InvalidOperationException) { }
            }
            _hostsAge.Restart();
        }

        internal static string Classify(bool host, bool virtualScreen, bool cache, bool encoding)
        {
            if (!host) return null;
            if (virtualScreen) return "UU virtual display";
            if (cache) return "UU display session";
            return encoding ? "UU video encoder" : null;
        }

        internal string Read()
        {
            if (SystemInformation.TerminalServerSession) return "Windows remote desktop";
            bool virtualScreen = false, nvidiaDisplay = false;
            var d = new Native.DISPLAY_DEVICE { cb = Marshal.SizeOf(typeof(Native.DISPLAY_DEVICE)) };
            for (uint i = 0; Native.EnumDisplayDevices(null, i, ref d, 0); ++i)
            {
                if ((d.StateFlags & 1) == 0) continue; // DISPLAY_DEVICE_ATTACHED_TO_DESKTOP
                var name = d.DeviceString ?? "";
                if (name.IndexOf("GameViewer", StringComparison.OrdinalIgnoreCase) >= 0) virtualScreen = true;
                if (name.IndexOf("NVIDIA", StringComparison.OrdinalIgnoreCase) >= 0) nvidiaDisplay = true;
            }
            // UU creates this file on connect and removes it on disconnect.
            // Ignore leftovers from a previous Windows boot. Never read its contents.
            bool cache = File.GetLastWriteTimeUtc(DisplayCache) >= _boot;
            if (!_hostsAge.IsRunning || _hostsAge.ElapsedMilliseconds >= 10000 ||
                (_hosts.Count == 0 && (cache || virtualScreen))) RefreshHosts();
            if (cache || virtualScreen)
                return Classify(_hosts.Count != 0, virtualScreen, cache, false);

            // The encoder starts before UU saves the display state. Only count
            // the local UU host, never a game, recording tool or other user.
            if (!nvidiaDisplay) { _nv.Dispose(); return null; }
            var encoders = _nv.Read();
            if (encoders.Count != 0 && !_hosts.Overlaps(encoders) && _hostsAge.ElapsedMilliseconds >= 1500)
                RefreshHosts();
            return Classify(_hosts.Count != 0, false, false, _hosts.Overlaps(encoders));
        }

        public void Dispose() { _nv.Dispose(); }

        // NVML is optional. Query the installed system driver without shelling
        // out or sampling GPU load, which can be zero for a static desktop.
        sealed class NvEncoders : IDisposable
        {
            [StructLayout(LayoutKind.Sequential)]
            struct Session
            {
                public uint id, pid, vgpu, codec, width, height, fps, latency;
            }
            const string Dll = "nvml.dll";
            [DllImport(Dll), DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
            static extern int nvmlInit_v2();
            [DllImport(Dll), DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
            static extern int nvmlShutdown();
            [DllImport(Dll), DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
            static extern int nvmlDeviceGetHandleByIndex_v2(uint index, out IntPtr device);
            [DllImport(Dll), DefaultDllImportSearchPaths(DllImportSearchPath.System32)]
            static extern int nvmlDeviceGetEncoderSessions(IntPtr device, ref uint count, [Out] Session[] data);

            readonly List<int> _pids = new List<int>();
            readonly Session[] _sessions = new Session[32];
            bool _initialized, _unavailable;
            IntPtr _device;

            internal List<int> Read()
            {
                _pids.Clear();
                if (_unavailable) return _pids;
                try
                {
                    if (!_initialized)
                    {
                        if (nvmlInit_v2() != 0) return _pids;
                        _initialized = true;
                        if (nvmlDeviceGetHandleByIndex_v2(0, out _device) != 0) { Dispose(); return _pids; }
                    }
                    uint count = (uint)_sessions.Length;
                    if (nvmlDeviceGetEncoderSessions(_device, ref count, _sessions) != 0)
                    {
                        Dispose();
                        return _pids;
                    }
                    for (int i = 0; i < count; i++) _pids.Add((int)_sessions[i].pid);
                }
                catch (DllNotFoundException) { _unavailable = true; }
                catch (EntryPointNotFoundException) { _unavailable = true; }
                catch (BadImageFormatException) { _unavailable = true; }
                return _pids;
            }

            public void Dispose()
            {
                if (!_initialized) return;
                _initialized = false;
                nvmlShutdown();
            }
        }
    }
}
