import java.util.List;

public class Main {
    static int parseAge(String text) {
        int age;
        try {
            age = Integer.parseInt(text);
        } catch (NumberFormatException e) {
            throw new IllegalArgumentException(
                    "\"" + text + "\" is not a number", e);
        }
        if (age < 0 || age > 130) {
            throw new IllegalArgumentException(
                    age + " is not a possible age");
        }
        return age;
    }

    public static void main(String[] args) {
        for (var text : List.of("42", "abc", "-5")) {
            try {
                int age = parseAge(text);
                System.out.println("Age: " + age);
            } catch (IllegalArgumentException e) {
                System.out.println(
                        "Error: " + e.getMessage());
            }
        }
    }
}
