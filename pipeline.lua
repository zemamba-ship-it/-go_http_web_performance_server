wrk.headers["Connection"] = "keep-alive"

init = function(args)
   local r = {}
   local n = 512
   for i = 1, n do
      r[i] = wrk.format("GET", "/metrics")
   end
   req = table.concat(r)
end

request = function()
   return req
end
