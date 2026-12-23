static counter int = 10
define twice(x)
    return x * 2
end
define get_counter()
    return counter
end
define bump()
    counter = counter + 1
    return counter
end
