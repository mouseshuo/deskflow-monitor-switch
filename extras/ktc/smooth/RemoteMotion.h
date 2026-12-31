// SPDX-License-Identifier: GPL-2.0-only WITH LicenseRef-OpenSSL-Exception
#pragma once

#include <algorithm>
#include <charconv>
#include <chrono>
#include <cstdint>
#include <optional>
#include <string_view>

namespace deskflow::server {

// Only the final absolute position goes through this scheduler. Deskflow still
// processes every delta, including edge crossings, in the original event order.
class RemoteMotion
{
public:
  using Clock = std::chrono::steady_clock;
  using Time = Clock::time_point;
  struct Point {
    int32_t x;
    int32_t y;
  };

  enum class TimerAction { Ignore, Flush, Switch };

  // Deskflow dispatches timers by target address. A subobject can share its
  // address with the containing Server, so route by the actual timer identity.
  static TimerAction classify(const void *expired, const void *motion, const void *handoff)
  {
    if (!expired || motion == handoff)
      return TimerAction::Ignore;
    if (expired == motion)
      return TimerAction::Flush;
    return expired == handoff ? TimerAction::Switch : TimerAction::Ignore;
  }

  static unsigned rate(const char *value)
  {
    if (!value || !*value)
      return 0;
    const std::string_view text(value);
    unsigned hz = 0;
    const auto end = text.data() + text.size();
    const auto result = std::from_chars(text.data(), end, hz);
    return result.ec == std::errc{} && result.ptr == end && hz >= 60 && hz <= 240 ? hz : 0;
  }

  explicit RemoteMotion(unsigned hz = 0)
      : m_period(hz ? std::chrono::duration_cast<Clock::duration>(std::chrono::seconds(1)) / hz
                    : Clock::duration::zero())
  {
  }

  bool enabled() const { return m_period > Clock::duration::zero(); }

  // Called even if the event loop is too busy to dispatch an expired timer.
  std::optional<Point> offer(Point point, Time now)
  {
    m_pending = point;
    if (now < m_next)
      return std::nullopt;
    return take(now);
  }

  double waitSeconds(Time now) const
  {
    return std::max(0.0001, std::chrono::duration<double>(m_next - now).count());
  }

  std::optional<Point> take(Time now)
  {
    const auto point = m_pending;
    if (point) {
      m_pending.reset();
      // Allow modest timer jitter without creating a catch-up burst after a stall.
      m_next = (now >= m_next && now - m_next < m_period / 4 ? m_next : now) + m_period;
    }
    return point;
  }

  void reset()
  {
    m_pending.reset();
    m_next = Time{};
  }

private:
  Clock::duration m_period;
  Time m_next{};
  std::optional<Point> m_pending;
};

} // namespace deskflow::server
