-- ani-tv: when mpv closes, write "<position> <duration>" (seconds) to the
-- file given by --script-opts=anitv-out=<path>, so playback can resume later.
local out = mp.get_opt("anitv-out")
local pos, dur = 0, 0
mp.observe_property("time-pos", "number", function(_, v) if v then pos = v end end)
mp.observe_property("duration", "number", function(_, v) if v then dur = v end end)
mp.register_event("end-file", function(e)
  if e.reason == "eof" and dur > 0 then pos = dur end
end)
mp.register_event("shutdown", function()
  if not out then return end
  local f = io.open(out, "w")
  if f then
    f:write(string.format("%.1f %.1f\n", pos, dur))
    f:close()
  end
end)
