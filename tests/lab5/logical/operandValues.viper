// and/or return the deciding operand, not a strict boolean
print(nil or "hi");   // expect: hi
print(false or nil);  // expect: null
print(1 and 2);        // expect: 2
print(nil and 2);     // expect: null

// only false and dead are falsey; 0 and "" are truthy
print(0 and 5);        // expect: 5
print("" and 5);       // expect: 5
print(0 or 5);         // expect: 0

// default-value idiom
let name = nil;
let shown = name or "guest";
print(shown); // expect: guest