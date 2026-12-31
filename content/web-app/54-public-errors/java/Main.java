public class Main {
    // PublicException has a message that visitors may read.
    static class PublicException extends RuntimeException {
        PublicException(String message, Throwable cause) {
            super(message, cause);
        }
    }

    static void signUp(String email) {
        switch (email) {
            case "" -> throw new PublicException(
                    "Enter an email address.", null);
            case "dewi@mail.example" ->
                throw new PublicException(
                        "This address is taken.",
                        new Exception("users_email_key"));
            case "budi@mail.example" ->
                throw new IllegalStateException(
                        "create a user: "
                        + "no connection to 10.0.0.7");
            default -> { }
        }
    }

    static void handle(String email) {
        System.out.printf("sign up \"%s\"%n", email);
        try {
            signUp(email);
            System.out.println("  page: Welcome!");
        } catch (PublicException e) {
            System.out.println("  page: " + e.getMessage());
        } catch (RuntimeException e) {
            System.out.println("  log:  " + e.getMessage());
            System.out.println(
                    "  page: Something went wrong.");
        }
    }

    public static void main(String[] args) {
        handle("");
        handle("dewi@mail.example");
        handle("budi@mail.example");
        handle("citra@mail.example");
    }
}
