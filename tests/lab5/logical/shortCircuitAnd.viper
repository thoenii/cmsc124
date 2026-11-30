// and skips the right side when the left is falsey
print(false and (1 / 0)); // expect: false
print(nil and (1 / 0));  // expect: null

// side effect proves the right side never ran
let x = 0;
false and (x = 1);
print(x); // expect: 0

// left is truthy, so the right side does run
true and (x = 1);
print(x); // expect: 1