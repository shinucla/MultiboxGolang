SLASH_MULTIBOX1 = "/mb"
SLASH_MULTIBOX2 = "/multibox"

SlashCmdList["MULTIBOX"] = function(msg)
    msg = string.trim and string.trim(msg) or (msg or ""):match("^%s*(.-)%s*$")
    local cmd, rest = msg:match("^(%S+)%s*(.*)$")
    cmd = string.lower(cmd or "")
    rest = rest or ""

    if cmd == "" or cmd == "help" then
        MultiboxControl.Print("Commands:")
        MultiboxControl.Print("  /mb follow <name>  - follow player")
        MultiboxControl.Print("  /mb assist         - assist focus/target")
        MultiboxControl.Print("  /mb syncfocus      - leader: party focus = your focus")
        MultiboxControl.Print("  /mb syncmount      - leader: party mount state = yours")
        MultiboxControl.Print("  /mb stop           - stop follow")
        MultiboxControl.Print("  /mb role leader|follower")
        MultiboxControl.Print("  /mb broadcast      - leader: tell party to follow")
        return
    end

    if cmd == "follow" then
        local name = rest
        if name == "" then
            name = UnitName("focus") or UnitName("target")
        end
        MultiboxControl.StartFollow(name)
    elseif cmd == "assist" then
        MultiboxControl.AssistFocus()
    elseif cmd == "syncfocus" then
        MultiboxControl.SyncFocus()
    elseif cmd == "syncmount" then
        MultiboxControl.SyncMount()
    elseif cmd == "stop" then
        MultiboxControl.StopFollow()
    elseif cmd == "role" then
        MultiboxControl.SetRole(rest)
    elseif cmd == "broadcast" then
        MultiboxControl.BroadcastFollow()
    else
        MultiboxControl.Print("Unknown command. Try /mb help")
    end
end
