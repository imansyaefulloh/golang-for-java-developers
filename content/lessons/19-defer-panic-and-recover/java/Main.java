import java.util.List;

record Room(String name) implements AutoCloseable {
    Room {
        System.out.println("Unlock the " + name);
    }

    @Override public void close() {
        System.out.println("Lock the " + name);
    }
}

public class Main {
    /** Always locks the room again, whatever happens. */
    static void clean(String name, List<String> windows) {
        try (var room = new Room(name)) {
            if (windows.isEmpty()) {
                System.out.println("Nothing to clean");
                return;
            }
            System.out.println("Clean the "
                    + windows.getFirst() + " window");
        }
    }

    public static void main(String[] args) {
        clean("kitchen", List.of("north"));
        clean("cellar", List.of());

        try (var room = new Room("attic")) {
            throw new IllegalStateException("a bat");
        } catch (IllegalStateException e) {
            System.out.println("Error: the job crashed: "
                    + e.getMessage());
        }
        System.out.println("Done for today");
    }
}
