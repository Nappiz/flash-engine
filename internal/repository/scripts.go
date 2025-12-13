package repository

const AtomicDecrScript = `
	local val = redis.call('get', KEYS[1])
	
	-- Kalau data gak ada di Redis (Lupa sync), return -1
	if not val then
		return -1
	end

	local stock = tonumber(val)
	if stock > 0 then
		redis.call('decr', KEYS[1])
		return 1
	end
	
	return 0
`
