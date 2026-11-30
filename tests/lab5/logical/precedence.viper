// and binds tighter than or
print(true or false and false);    // expect: true
print((true or false) and false);  // expect: false
print(false and true or true);     // expect: true

// comparison and equality bind tighter than and/or
print(1 < 2 and 2 < 3);            // expect: true
print(1 == 2 or 2 == 2);           // expect: true

// assignment binds looser than or
let b = false or "set";
print(b); // expect: set