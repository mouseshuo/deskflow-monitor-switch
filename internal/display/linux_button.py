"""X11 helper embedded by Deskflow Monitor Switch. The pipe emits only 'ready' or 'left'."""

import ctypes as ct
import select

P = ct.c_void_p
I = ct.c_int
U = ct.c_ulong
B = ct.c_ubyte


class EventMask(ct.Structure):
    _fields_ = [("device", I), ("length", I), ("mask", ct.POINTER(B))]


class Cookie(ct.Structure):
    _fields_ = [
        ("type", I), ("serial", U), ("synthetic", I), ("display", P),
        ("extension", I), ("kind", I), ("cookie", ct.c_uint), ("data", P),
    ]


class RawButton(ct.Structure):
    # Prefix of XIRawEvent through the button number. No coordinates.
    _fields_ = [
        ("type", I), ("serial", U), ("synthetic", I), ("display", P),
        ("extension", I), ("kind", I), ("time", U), ("device", I),
        ("source", I), ("detail", I),
    ]


def bind(lib, name, result, *args):
    fn = getattr(lib, name)
    fn.restype, fn.argtypes = result, args
    return fn


def main():
    xlib = ct.CDLL("libX11.so.6")
    xi = ct.CDLL("libXi.so.6")
    dpy = bind(xlib, "XOpenDisplay", P, ct.c_char_p)(None)
    if not dpy:
        return 1
    extension = bind(xlib, "XQueryExtension", I, P, ct.c_char_p, P, P, P)
    version = bind(xi, "XIQueryVersion", I, P, P, P)
    subscribe = bind(xi, "XISelectEvents", I, P, U, P, I)
    root = bind(xlib, "XDefaultRootWindow", U, P)(dpy)
    fd = bind(xlib, "XConnectionNumber", I, P)(dpy)
    pending = bind(xlib, "XPending", I, P)
    read = bind(xlib, "XNextEvent", I, P, P)
    data = bind(xlib, "XGetEventData", I, P, P)
    free = bind(xlib, "XFreeEventData", None, P, P)
    ref = ct.byref
    opcode, event, error = I(), I(), I()
    if not extension(dpy, b"XInputExtension", ref(opcode), ref(event), ref(error)):
        return 1
    major, minor = I(2), I(1)
    if version(dpy, ref(major), ref(minor)) != 0 or major.value < 2:
        return 1

    # XIAllMasterDevices, XI_RawButtonPress only. select() blocks in
    # the kernel between events. No keyboard, motion or button-up mask.
    press = 15
    bits = (B * 2)(0, 1 << (press - 8))
    mask = EventMask(1, len(bits), bits)
    if subscribe(dpy, root, ref(mask), 1) != 0:
        return 1
    bind(xlib, "XSync", I, P, I)(dpy, 0)
    print("ready", flush=True)

    buf = (ct.c_long * 24)()  # XEvent union
    cookie = Cookie.from_buffer(buf)
    while True:
        if not pending(dpy):
            available, _, _ = select.select([fd, 0], [], [])
            if 0 in available:  # parent exited or closed its pipe
                return 0
            continue
        read(dpy, ref(buf))
        if (cookie.type != 35 or cookie.synthetic or
                cookie.extension != opcode.value or cookie.kind != press):
            continue
        if data(dpy, ref(cookie)):
            try:
                if cookie.data and RawButton.from_address(cookie.data).detail == 1:
                    print("left", flush=True)
            finally:
                free(dpy, ref(cookie))


if __name__ == "__main__":
    raise SystemExit(main())
