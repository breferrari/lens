-- send: types if the pane shows the lines in rex.args.part once, and the record that counts is still rex.args.id.
-- With rex.args.calm, a list of states, it may be any record of rex.args.pid in one of them, as long as none asks.
local function same() -- the rule of core.Seen: one that asks counts whatever is beside it, else the only one without an id
	local all, asking = ask("program_status").records, {}
	for _, r in ipairs(all) do
		if r.state == a.asking then asking[#asking + 1] = r end
	end
	if #asking == 0 then
		for _, r in ipairs(all) do
			if not r.id or r.id == "" then asking[#asking + 1] = r end
		end
	elseif a.calm then
		return false
	end
	if #asking ~= 1 then return false end
	local r = asking[1]
	if not a.calm then return r.updated_at == a.id end
	for _, s in ipairs(a.calm) do
		if r.state == s then return r.owner ~= nil and r.owner.pid == a.pid end
	end
	return false
end
local function shown()
	local rows, cursor = screen(a.above)
	local n, at = 0, 0
	for i = 0, #rows - #a.part do
		local all = true
		for j, l in ipairs(a.part) do
			if rows[i + j] ~= l then all = false break end
		end
		if all then n, at = n + 1, i end
	end
	if n ~= 1 or not a.shows then return n == 1 end
	return cursor ~= nil and cursor.row - at == a.cursor.row and cursor.col == a.cursor.col
end
local function still() -- whether the pane shows what screen read last. One call, or two if the text is long
	local f = format()
	if not drawn.at then return not f.id and f.content == drawn.text end
	return f.id ~= nil and f.total == drawn.total and tail(f, drawn.at) == drawn.text
end
local function holds() -- whether the box has exactly the text that was typed. White space is where the pane broke it
	local rows, from, to = (screen())
	for i = #rows, 1, -1 do
		if not to then
			if rows[i] == a.part[#a.part] then to = i end
		elseif rows[i] == a.part[1] then
			from = i
			break
		end
	end
	if not from then return false end
	local text = table.concat(rows, "", from + 1, to - 1)
	return text:gsub("\27%[[%d;:]*[A-Za-z]", ""):gsub("\194\160", ""):gsub("%s", "") == a.shows
end
-- From here on an error may mean that something has arrived.
local function write(text)
	if a.dry then return end
	if ask("write", { data = text }).bytes_written ~= #text then error("write: not all of it was taken", 0) end
end
local keys = { left = "\27[D", right = "\27[C" }
local by -- which check stopped it, for the log
local function type_it()
	if a.press then write(keys[a.press]) return end
	if a.text ~= "" then write(a.text) end
	if not a.enter then return end
	if a.text ~= "" then
		rex.sleep(0.3) -- a text and Enter that arrive together are taken as a paste
		if a.shows and not a.dry then
			local ok = holds()
			for _ = 1, 20 do -- a busy computer draws it later
				if ok then break end
				rex.sleep(0.1)
				ok = holds()
			end
			if not ok then by = "box" error("typed, but not sent: the box has more in it", 0) end
		end
		if not same() then by = "record" error("typed, but not sent: something else was asked", 0) end
		if a.page and a.shows and not a.dry and not still() then by = "screen" error("typed, but not sent: the screen changed", 0) end
	end
	write("\r")
end

-- The record comes last: reading a long scrollback takes time, and between the record and the key there is nothing. But
-- all pages of a dialog have one record, so for them the screen is read once more after it.
local ok, open = pcall(function()
	if a.press and not keys[a.press] then error("a key that Lens does not know", 0) end
	attach()
	if not shown() then by = "screen" return false end
	if not same() then by = "record" return false end
	if a.page and not still() then by = "screen" return false end
	return true
end)
if not ok then return { outcome = "failed", why = tostring(open), by = "terminal" } end
if not open then return { outcome = "changed", by = by } end
local done, why = pcall(type_it)
if not done then return { outcome = "unclear", why = tostring(why), by = by or "terminal" } end
return { outcome = "sent" }
