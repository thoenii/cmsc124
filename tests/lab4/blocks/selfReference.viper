let a = "outer";
{
  let a = a;
  print(a);   // expect: outer
}