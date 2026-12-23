-- look: the records of a pane, its visible rows, and the records again
attach()
local function some(t) if t and #t > 0 then return t end end -- an empty table would be printed as {}
local before = ask("program_status").records
local lines, cursor = screen()
return { before = some(before), lines = some(lines), cursor = cursor, after = some(ask("program_status").records) }
