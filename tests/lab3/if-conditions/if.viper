if (true) print("yes"); // expect: yes
if (false) print("yes"); else print("no"); // expect: no
if (0) print("zero is truthy"); // expect: zero is truthy
if ("") print("empty string is truthy"); // expect: empty string is truthy
if (nil) print("x"); else print("nil is falsey"); // expect: nil is falsey
if (!nil) print("not nil"); // expect: not nil
{ print("in block"); } // expect: in block