// chains are left-associative and stop at the first decider
print(false or false or 3);    // expect: 3
print(1 and 2 and 3);          // expect: 3
print(1 and nil and 3);       // expect: null
print(nil or false or nil);  // expect: null