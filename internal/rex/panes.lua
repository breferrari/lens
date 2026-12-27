-- panes: every terminal pane of every session, with its processes and its status records
local function call(method, args)
	local r, e = rex.call(method, args)
	if not r then error(method .. ": " .. tostring(e), 0) end
	return r
end
local function some(t) if t and #t > 0 then return t end end -- an empty table would be printed as {}
local panes = {}
for _, s in ipairs(call("session.list", {}).sessions or {}) do
	-- a script has to attach to a session before it can look into it, and gets the view with that
	local v, gone = rex.call("session.attach", { session_id = s.session_id })
	if not v and not tostring(gone):find("not_found") then error("session.attach: " .. tostring(gone), 0) end
	for _, w in ipairs(v and v.view.windows or {}) do
		local count = 0 -- of every kind, because the list below leaves out those without a program
		for _, l in ipairs(w.layers) do count = count + #l.blocks end
		for _, l in ipairs(w.layers) do
			for _, b in ipairs(l.blocks) do
				local function ask(m)
					return rex.call("block.method", { session_id = s.session_id, block_id = b.block_id, method = m, args = {} })
				end
				local p = ask("process") -- a pane that is not a terminal, or has just closed, has none
				if p then
					local r, e = ask("program_status")
					panes[#panes + 1] = { session = s.session_id, label = s.label, window = w.window_id, zoomed = b.block_id == w.tiled_zoomed_block_id or b.block_id == w.zoomed_block_id, alone = count == 1, id = b.block_id, process = p, records = r and some(r.records), failed = e and tostring(e) }
				end
			end
		end
	end
end
return { panes = some(panes) }
