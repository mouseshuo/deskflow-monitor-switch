// SPDX-License-Identifier: GPL-2.0-only WITH LicenseRef-OpenSSL-Exception
#include "RemoteMotion.h"
#include <cstdlib>
#include <iostream>
#include <vector>

using deskflow::server::RemoteMotion;
using namespace std::chrono_literals;
using Point = RemoteMotion::Point;
using Time = RemoteMotion::Time;

static int checks = 0;
static void check(bool pass, const char *what)
{
  ++checks;
  if (!pass) {
    std::cerr << "FAIL " << what << '\n';
    std::exit(1);
  }
}

static void replay(unsigned hz, int source, int seconds)
{
  RemoteMotion scheduler(hz);
  Time epoch = Time{} + 10s, now = epoch, due{};
  std::vector<int> seen;
  auto deliver = [&](std::optional<Point> p) {
    if (!p) return;
    if (p->y != -p->x || (!seen.empty() && p->x <= seen.back()))
      std::exit(2);
    seen.push_back(p->x);
    due = Time{};
  };
  const int count = source * seconds;
  for (int i = 0; i < count; ++i) {
    now = epoch + std::chrono::nanoseconds(1000000000LL * i / source);
    if (due != Time{} && due < now)
      deliver(scheduler.take(due));
    auto point = scheduler.offer({i, -i}, now);
    if (point) {
      deliver(point);
    } else if (due == Time{}) {
      due = now + std::chrono::duration_cast<RemoteMotion::Clock::duration>(
                    std::chrono::duration<double>(scheduler.waitSeconds(now)));
    }
  }
  if (due != Time{})
    deliver(scheduler.take(due));
  check(seen.front() == 0, "first point immediate");
  check(seen.back() == count - 1, "last point exact");
  check(seen.size() <= (hz ? hz * seconds + 2 : count), "bounded reports");
  const int expected = hz && source > int(hz) ? hz * seconds : count;
  check(int(seen.size()) >= expected - 1, "sustained cadence");
  std::cout << source << " Hz -> " << hz << " Hz, " << count << " moves / "
            << seen.size() << " reports, end error = 0\n";
}

int main()
{
  int input, handoff, stale;
  using Action = RemoteMotion::TimerAction;
  check(RemoteMotion::classify(&input,&input,nullptr)==Action::Flush, "only movement timer active");
  check(RemoteMotion::classify(&input,&input,&handoff)==Action::Flush, "motion with switch armed");
  check(RemoteMotion::classify(&handoff,&input,&handoff)==Action::Switch, "switch with motion pending");
  check(RemoteMotion::classify(&handoff,nullptr,&handoff)==Action::Switch, "switch only");
  check(RemoteMotion::classify(nullptr,nullptr,nullptr)==Action::Ignore, "no active timer");
  check(RemoteMotion::classify(&stale,&input,&handoff)==Action::Ignore, "cancelled timer ignored");
  check(RemoteMotion::classify(&stale,nullptr,nullptr)==Action::Ignore, "late timer ignored");
  check(RemoteMotion::classify(&input,&input,&input)==Action::Ignore, "ambiguous timer ignored");
  for (const auto v : {"", "0", "59", "241", "-1", "125hz", " 100", "0125.0", "999999999999999999999"})
    check(RemoteMotion::rate(v) == 0, "invalid configuration");
  check(RemoteMotion::rate(nullptr) == 0, "default disabled");
  check(RemoteMotion::rate("125") == 125, "configured 125 Hz");
  check(RemoteMotion::rate("60") == 60 && RemoteMotion::rate("240") == 240, "rate limits");
  for (unsigned hz : {0, 80, 100, 120, 125, 144, 160})
    for (int source : {60, 125, 500, 1000, 8000})
      replay(hz, source, 4);

  RemoteMotion scheduler(125);
  auto now = Time{} + 100s;
  check(scheduler.offer({30,20},now).has_value(), "immediate start");
  check(!scheduler.offer({44,25},now+1ms), "coalesce");
  check(!scheduler.offer({67,51},now+2ms), "replace pending");
  auto atButton = scheduler.take(now+2ms);
  check(atButton && atButton->x == 67 && atButton->y == 51, "flush before button down");
  check(!scheduler.take(now+3ms), "no duplicate on wheel or key");
  check(!scheduler.offer({70,60},now+4ms), "drag queued");
  auto atRelease = scheduler.take(now+5ms);
  check(atRelease && atRelease->x == 70 && atRelease->y == 60, "flush before release");
  check(!scheduler.offer({15,19},now+6ms), "pending before disconnect");
  scheduler.reset();
  check(!scheduler.take(now+30ms), "no replay after disconnect");
  check(scheduler.offer({1,-2},now+7ms).has_value(), "fresh client");
  check(!scheduler.offer({22,4},now+8ms), "arm watchdog");
  auto overdue = scheduler.offer({45,4},now+30ms);
  check(overdue && overdue->x == 45, "timer starved under load");
  check(!scheduler.offer({46,4},now+31ms), "no catch-up burst");
  std::cout << "PASS " << checks << " checks\n";
}
