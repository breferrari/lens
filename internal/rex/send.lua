-- send: types if the pane shows the lines in rex.args.part once, and the record that counts is still rex.args.id
local function same() -- the rule of core.Seen: one that asks counts whatever is beside it, else there may be only one
	local all, asking = ask("program_status").records, {}
	for _, r in ipairs(all) do
		if r.state == a.asking then asking[#asking + 1] = r end
	end
	if #asking > 0 then all = asking end
	return #all == 1 and all[1].updated_at == a.id
end
local function shown()
	local rows, n = screen(), 0
	for i = 0, #rows - #a.part do
		local all = true
		for j, l in ipairs(a.part) do
			if rows[i + j] ~= l then all = false break end
		end
		if all then n = n + 1 end
	end
	return n == 1
end
-- From here on an error may mean that something has arrived.
local function write(text)
	if a.dry then return end
	if ask("write", { data = text }).bytes_written ~= #text then error("write: not all of it was taken", 0) end
end
local function type_it()
	if a.text ~= "" then write(a.text) end
	if not a.enter then return end
	if a.text ~= "" then
		rex.sleep(0.3) -- a text and Enter that arrive together are taken as a paste
		if not same() then error("the text is typed, but Enter was not pressed, because something else was asked", 0) end
	end
	write("\r")
end

-- The record comes last: reading a long scrollback takes time, and between the record and the key there is nothing.
local ok, open = pcall(function() attach() return shown() and same() end)
if not ok then return { outcome = "failed", why = tostring(open) } end
if not open then return { outcome = "changed" } end
local done, why = pcall(type_it)
if not done then return { outcome = "unclear", why = tostring(why) } end
return { outcome = "sent" }
