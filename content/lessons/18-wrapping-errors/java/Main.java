import java.util.List;

class UnknownException extends RuntimeException {
    UnknownException() { super("unknown recipe"); }
}

class AmountException extends RuntimeException {
    final String ingredient;

    AmountException(String ingredient, String amount) {
        super("bad amount of " + ingredient + ": " + amount);
        this.ingredient = ingredient;
    }
}

class CookException extends RuntimeException {
    CookException(String recipe, RuntimeException cause) {
        super("cook " + recipe + ": " + cause.getMessage(),
                cause);
    }
}

public class Main {
    static void read(String recipe) {
        switch (recipe) {
            case "soup" -> { }
            case "bread" ->
                throw new AmountException("flour", "lots");
            default -> throw new UnknownException();
        }
    }

    static String advice(Throwable cause) {
        return switch (cause) {
            case UnknownException e -> "Try another book";
            case AmountException e -> "Fix " + e.ingredient;
            default -> "Try again";
        };
    }

    static void cook(String recipe) {
        try {
            read(recipe);
        } catch (RuntimeException e) {
            throw new CookException(recipe, e);
        }
    }

    public static void main(String[] args) {
        var recipes = List.of("soup", "bread", "pizza");
        for (String recipe : recipes) {
            try {
                cook(recipe);
                System.out.println(recipe + " is ready");
            } catch (CookException e) {
                String message = e.getMessage();
                System.out.println("Error: " + message);
                String advice = advice(e.getCause());
                System.out.println("  " + advice);
            }
        }
    }
}
