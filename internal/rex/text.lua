-- text: the last lines of many panes, with what is in the scrollback. It only looks. rex.args names the panes.
local attached = {}
local function ask(p, method, args)
	local r, e = rex.call("block.method", { session_id = p.session, block_id = p.block, method = method, args = args })
	if not r then error(method .. ": " .. tostring(e), 0) end
	return r
end
local function read(p)
	if not attached[p.session] then -- a script has to attach to a session before it can look into it
		local r, e = rex.call("session.attach", { session_id = p.session })
		if not r then error("session.attach: " .. tostring(e), 0) end
		attached[p.session] = true
	end
	local f = ask(p, "format", { format = "text", max_bytes = 65536 })
	local text = f.content
	if f.id then -- a long text comes in pieces: only its end is read, and that may begin in the middle of a line
		local at = math.max(0, f.total - 65536)
		text = ""
		repeat
			local b = ask(p, "blob_read", { id = f.id, offset = at + #text, max_bytes = 983040 })
			text = text .. b.data
		until b.eof or b.data == ""
		text = text:gsub("^[^\n]*\n", "", 1)
	end
	local lines = {}
	for l in (text .. "\n"):gmatch("(.-)\r?\n") do lines[#lines + 1] = l end
	while lines[#lines] == "" do lines[#lines] = nil end
	return table.concat(lines, "\n", math.max(1, #lines - rex.args.lines + 1))
end
local texts = {}
for i, p in ipairs(rex.args.panes) do
	local ok, said = pcall(read, p)
	texts[i] = ok and { text = said } or { failed = tostring(said) }
end
return { texts = texts }
