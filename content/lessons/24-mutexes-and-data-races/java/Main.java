import java.util.concurrent.Executors;

/** Counts visitors. Many threads can use it. */
class Counter {
    private int total;

    synchronized void add() {
        int before = total;
        Thread.yield(); // lets others go first
        total = before + 1;
    }

    synchronized int total() {
        return total;
    }
}

public class Main {
    public static void main(String[] args) {
        var counter = new Counter();
        try (var doors = Executors.newFixedThreadPool(4)) {
            for (int door = 0; door < 4; door++) {
                doors.submit(() -> {
                    for (int i = 0; i < 1000; i++) {
                        counter.add();
                    }
                });
            }
        } // waits for all doors
        System.out.println("Visitors: " + counter.total());
    }
}
