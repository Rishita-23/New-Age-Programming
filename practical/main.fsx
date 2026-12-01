
// (a) Function that applies another function twice
let applyTwice f x =
    f (f x)

let result1 = applyTwice (fun x -> x * 2) 7
printfn "Apply Twice Result: %d" result1

// (b) Curried function and partial application
let add x y = x + y

let addFive = add 5

let result2 = [1; 2; 3] |> List.map addFive
printfn "Add Five Result: %A" result2

// (c) Pipe operator, filter, map and sum
let result3 =
    [1 .. 6]
    |> List.filter (fun x -> x % 2 <> 0)
    |> List.map (fun x -> x * x)
    |> List.sum

printfn "Sum of Squares of Odd Numbers: %d" result3