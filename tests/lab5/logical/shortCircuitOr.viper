// or skips the right side when the left is truthy
print(true or (1 / 0)); // expect: true
print(1 or (1 / 0));    // expect: 1

let x = 0;
true or (x = 1);
print(x); // expect: 0

// left is falsey, so the right side does run
false or (x = 1);
print(x); // expect: 1