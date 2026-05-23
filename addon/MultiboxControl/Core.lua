local ADDON = "MultiboxControl"
local PREFIX = "MBCTRL"

MultiboxControlDB = MultiboxControlDB or {}
local db = MultiboxControlDB

local defaults = {
    role = "follower",
    followTarget = nil,
    following = false,
}

local function applyDefaults()
    for k, v in pairs(defaults) do
        if db[k] == nil then
            db[k] = v
        end
    end
end

local frame = CreateFrame("Frame")
frame:RegisterEvent("PLAYER_LOGIN")
frame:RegisterEvent("PARTY_MEMBERS_CHANGED")
frame:RegisterEvent("CHAT_MSG_ADDON")

local function printMsg(msg)
    DEFAULT_CHAT_FRAME:AddMessage("|cff33ccff[MB]|r " .. tostring(msg))
end

local function unitName(unit)
    if not UnitExists(unit) then
        return nil
    end
    return UnitName(unit)
end

local function stopFollow()
    db.following = false
    db.followTarget = nil
    frame:SetScript("OnUpdate", nil)
    printMsg("Follow stopped.")
end

local function startFollow(name)
    if not name or name == "" then
        printMsg("Usage: /mb follow <name>")
        return
    end
    db.followTarget = name
    db.following = true
    frame:SetScript("OnUpdate", function(_, elapsed)
        frame.elapsed = (frame.elapsed or 0) + elapsed
        if frame.elapsed < 0.25 then
            return
        end
        frame.elapsed = 0
        if not db.following then
            return
        end
        local target = db.followTarget
        if not target then
            return
        end
        if UnitName("target") == target then
            return
        end
        for i = 1, 4 do
            local u = "party" .. i
            if UnitExists(u) and UnitName(u) == target then
                FollowUnit(u)
                return
            end
        end
        TargetUnit(target)
    end)
    printMsg("Following " .. name)
end

local function applyFocusName(name)
    if not name or name == "" then
        printMsg("No focus name.")
        return
    end
    for i = 1, 4 do
        local u = "party" .. i
        if UnitExists(u) and UnitName(u) == name then
            RunMacroText("/focus " .. u)
            printMsg("Focus: " .. name)
            return
        end
    end
    if UnitExists("target") and UnitName("target") == name then
        RunMacroText("/focus")
        printMsg("Focus: " .. name)
        return
    end
    RunMacroText("/targetexact " .. name)
    if UnitExists("target") and UnitName("target") == name then
        RunMacroText("/focus")
        printMsg("Focus: " .. name)
        return
    end
    printMsg("Could not focus " .. name)
end

local function applyMountState(mounted)
    if mounted then
        if IsMounted() then
            return
        end
        local n = GetNumCompanions and GetNumCompanions("MOUNT") or 0
        if n > 0 then
            CallCompanion("MOUNT", 1)
            printMsg("Mounting.")
            return
        end
        printMsg("No mount companion found.")
        return
    end
    if IsMounted() then
        if Dismount then
            Dismount()
        else
            RunMacroText("/dismount")
        end
        printMsg("Dismounted.")
    end
end

local function syncMountBroadcast()
    if db.role ~= "leader" then
        printMsg("Only leader can sync mount.")
        return
    end
    local mounted = IsMounted() and "1" or "0"
    if GetNumPartyMembers() == 0 then
        printMsg("Not in a party — followers will not receive mount sync.")
    end
    SendAddonMessage(PREFIX, "MOUNT:" .. mounted, "PARTY")
    if mounted == "1" then
        printMsg("Sync mount: mounted")
    else
        printMsg("Sync mount: dismounted")
    end
end

local function syncFocusBroadcast()
    if db.role ~= "leader" then
        printMsg("Only leader can sync focus.")
        return
    end
    if not UnitExists("focus") then
        printMsg("Leader has no focus.")
        return
    end
    local name = UnitName("focus")
    if not name then
        printMsg("Leader has no focus.")
        return
    end
    if GetNumPartyMembers() == 0 then
        printMsg("Not in a party — followers will not receive focus sync.")
    end
    SendAddonMessage(PREFIX, "FOCUS:" .. name, "PARTY")
    printMsg("Sync focus: " .. name)
end

local function assistFocus()
    if UnitExists("focus") then
        AssistUnit("focus")
        printMsg("Assisting focus.")
        return
    end
    if UnitExists("target") then
        AssistUnit("target")
        printMsg("Assisting target.")
        return
    end
    printMsg("No focus or target to assist.")
end

local function setRole(role)
    role = string.lower(role or "")
    if role ~= "leader" and role ~= "follower" then
        printMsg("Role must be leader or follower.")
        return
    end
    db.role = role
    printMsg("Role set to " .. role)
    if role == "leader" and GetNumPartyMembers() > 0 then
        SendAddonMessage(PREFIX, "LEADER:" .. UnitName("player"), "PARTY")
    end
end

local function broadcastFollow()
    if db.role ~= "leader" then
        printMsg("Only leader can broadcast follow.")
        return
    end
    local name = UnitName("player")
    SendAddonMessage(PREFIX, "FOLLOW:" .. name, "PARTY")
    printMsg("Broadcast follow to party.")
end

local function onAddonMessage(prefix, message, _, sender)
    if prefix ~= PREFIX or sender == UnitName("player") then
        return
    end
    if db.role ~= "follower" then
        return
    end
    local cmd, arg = message:match("^(%w+):(.+)$")
    if cmd == "FOLLOW" and arg then
        startFollow(arg)
    elseif cmd == "LEADER" and arg then
        printMsg("Leader is " .. arg)
    elseif cmd == "FOCUS" and arg then
        applyFocusName(arg)
    elseif cmd == "MOUNT" and arg then
        applyMountState(arg == "1")
    end
end

frame:SetScript("OnEvent", function(_, event, ...)
    if event == "PLAYER_LOGIN" then
        applyDefaults()
        printMsg("Loaded. Commands: /mb follow|assist|syncfocus|syncmount|stop|role|broadcast")
    elseif event == "PARTY_MEMBERS_CHANGED" then
        if db.role == "leader" and GetNumPartyMembers() > 0 then
            SendAddonMessage(PREFIX, "LEADER:" .. UnitName("player"), "PARTY")
        end
    elseif event == "CHAT_MSG_ADDON" then
        onAddonMessage(...)
    end
end)

_G.MultiboxControl = {
    StartFollow = startFollow,
    StopFollow = stopFollow,
    AssistFocus = assistFocus,
    SyncFocus = syncFocusBroadcast,
    SyncMount = syncMountBroadcast,
    SetRole = setRole,
    BroadcastFollow = broadcastFollow,
    Print = printMsg,
}
