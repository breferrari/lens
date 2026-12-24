-- focus: goes to the pane in rex.args.to, and shows it in the app that shows the pane in rex.args.from, which is Lens.
-- The focus belongs to the server. Which tab an app shows is up to the app, so it has to be asked, and may refuse.
local to, from = rex.args.to, rex.args.from
local function call(method, args)
	local r, e = rex.call(method, args)
	if not r then error(method .. ": " .. tostring(e), 0) end
	return r
end
local function window(at) -- the tab that a pane is in, and whether the pane is in front there
	if at.session == "" then return end
	local view = call("session.attach", { session_id = at.session }).view
	for _, w in ipairs(view.windows or {}) do
		for _, l in ipairs(w.layers) do
			for _, b in ipairs(l.blocks) do
				if b.block_id == at.block then
					return w.window_id, w.window_id == view.active_window_id and w.focused_block_id == at.block
				end
			end
		end
	end
end
local there, front = window(to)
local here = window(from)
if not there then error("the pane is gone", 0) end
local why
if there ~= here then
	-- An app that shows a pane gives it its size, and is then its owner. With none, no app is asked: a guess could change
	-- what is on another device.
	local size = here and rex.call("block.method", { session_id = from.session, block_id = from.block, method = "size", args = {} })
	if size and size.owner then
		local ok, e = rex.call("client.perform", {
			client_id = size.owner, action = "session.select", timeout_ms = 5000,
			args = { session_id = to.session, window_id = there },
		})
		if not ok then why = tostring(e) end
	else
		why = "nobody"
	end
end
-- This also ends the zoom of another pane in that tab. It changes nothing if the pane is in front already.
call("session.focus_block", { session_id = to.session, block_id = to.block })
if not why and front and there == here and to.block ~= from.block then
	why = "front"
elseif not why and not select(2, window(to)) then
	why = "behind"
end
return { why = why }
