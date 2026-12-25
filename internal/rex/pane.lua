-- what look and send share: one pane, its records and its visible rows. rex.args names the pane.
local a = rex.args
local function attach() -- a script has to attach to a session before it can look into it
	local r, e = rex.call("session.attach", { session_id = a.session })
	if not r then error("session.attach: " .. tostring(e), 0) end
end
local function ask(method, args)
	local r, e = rex.call("block.method", { session_id = a.session, block_id = a.block, method = method, args = args or {} })
	if not r then error(method .. ": " .. tostring(e), 0) end
	return r
end
local function split(text)
	local lines = {}
	for l in (text .. "\r\n"):gmatch("(.-)\r\n") do lines[#lines + 1] = l end
	return lines
end
local function format() return ask("format", { format = "vt", extra_cursor = true, max_bytes = 65536 }) end
local function tail(f, at) -- of a text that comes in pieces, from a byte on
	local text = ""
	repeat
		local b = ask("blob_read", { id = f.id, offset = at + #text, max_bytes = 983040 })
		text = text .. b.data
	until b.eof or b.data == ""
	return text
end
local drawn -- what screen read last, as Rex gave it: the text with the cursor, or the end of a long one
-- Rex 1.0.1 gives the scrollback and the visible rows as one text, a line for each row, empty ones too. So the
-- visible rows are the last ones, as many as the pane is high. A long text comes in pieces: only its end is read.
-- After them comes where the cursor is, counted from 1. With above, so many rows of the scrollback stand before them, or
-- as many as there are. That number comes last.
local function screen(above)
	above = above or 0
	for _ = 1, 3 do
		local size, f = ask("size"), format()
		local lines = not f.id and split(f.content)
		drawn = { text = f.content }
		local bytes = 65536
		while not lines do
			local at = math.max(0, f.total - bytes)
			drawn = { text = tail(f, at), at = at, total = f.total }
			lines = split(drawn.text)
			if at > 0 then
				table.remove(lines, 1) -- it may have begun in the middle
				if #lines < size.rows + above then lines, bytes = nil, bytes * 8 end
			end
		end
		local now = ask("size")
		if now.rows == size.rows and now.columns == size.columns then
			if #lines < size.rows then error("the pane gave fewer lines than it has", 0) end
			above = math.min(above, #lines - size.rows)
			local rows = {}
			for i = #lines - size.rows - above + 1, #lines do rows[#rows + 1] = lines[i] end
			local last, row, col = rows[#rows]:match("^(.*)\27%[(%d+);(%d+)H$")
			if not last then return rows, nil, above end
			rows[#rows] = last
			return rows, { row = tonumber(row) + above, col = tonumber(col) }, above
		end
	end
	error("the pane keeps changing its size", 0)
end
