import type { Language } from "@/features/lesson/lessonTypes";

/** Lines to point out are counted from 1. */
type Sample = { code: string; key: readonly number[] };

export type Example = { name: string; lesson: string; note: string } & Record<Language, Sample>;

/** The comparisons at the top of the home page. */
export const examples: readonly Example[] = [
  {
    name: "Errors",
    lesson: "errors-instead-of-exceptions",
    note: "In Go, an error is a value that a function returns. You see at the call what can go wrong.",
    java: {
      key: [1, 4],
      code: `try {
    var port = Integer.parseInt(text);
    start(port);
} catch (NumberFormatException e) {
    System.out.println("not a number");
}`,
    },
    go: {
      key: [1, 2],
      code: `port, err := strconv.Atoi(text)
if err != nil {
    fmt.Println("not a number")
    return
}
start(port)`,
    },
  },
  {
    name: "Interfaces",
    lesson: "interfaces",
    note: "The Go type never mentions Shape. It has the right method, and that is enough.",
    java: {
      key: [3],
      code: `interface Shape { double area(); }

record Square(double side) implements Shape {
    public double area() {
        return side * side;
    }
}`,
    },
    go: {
      key: [3, 5],
      code: `type Shape interface{ Area() float64 }

type Square struct{ side float64 }

func (s Square) Area() float64 {
    return s.side * s.side
}`,
    },
  },
  {
    name: "Concurrency",
    lesson: "goroutines-and-channels",
    note: "The word go starts a goroutine. A channel carries its result back, and the arrow shows the way.",
    java: {
      key: [3, 7],
      code: `var answers = new LinkedBlockingQueue<String>();

Thread.startVirtualThread(() -> {
    answers.add(download(url));
});

System.out.println(answers.take());`,
    },
    go: {
      key: [3, 7],
      code: `answers := make(chan string)

go func() {
    answers <- download(url)
}()

fmt.Println(<-answers)`,
    },
  },
  {
    name: "Lists",
    lesson: "slices-and-arraylist",
    note: "A slice needs no constructor. append returns the longer slice, so you assign it back.",
    java: {
      key: [1, 2, 3],
      code: `var names = new ArrayList<String>();
names.add("Rani");
names.add("Budi");

for (var name : names) {
    System.out.println(name);
}`,
    },
    go: {
      key: [1, 2, 3],
      code: `var names []string
names = append(names, "Rani")
names = append(names, "Budi")

for _, name := range names {
    fmt.Println(name)
}`,
    },
  },
];
