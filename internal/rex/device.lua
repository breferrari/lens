-- device: which app shows the pane in rex.args. That is the one that gives the pane its size. Only for the log.
local function call(method, args)
	local r, e = rex.call(method, args)
	if not r then error(method .. ": " .. tostring(e), 0) end
	return r
end
call("session.attach", { session_id = rex.args.session })
local size = call("block.method", { session_id = rex.args.session, block_id = rex.args.block, method = "size", args = {} })
if not size.owner then return { platform = "" } end
local info = call("client.inspect", { client_id = size.owner }).client.info or {}
return { platform = info.platform or "", version = info.version }
