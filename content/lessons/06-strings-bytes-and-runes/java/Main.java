import static java.nio.charset.StandardCharsets.UTF_8;

public class Main {
    static int bytes(String text) {
        return text.getBytes(UTF_8).length;
    }

    public static void main(String[] args) {
        String sign = "Café 🍰";

        System.out.println("Bytes: " + bytes(sign));
        long characters = sign.codePoints().count();
        System.out.println("Characters: " + characters);
        System.out.println("Capitals: " + sign.toUpperCase());

        sign.codePoints().mapToObj(Character::toString)
                .filter(c -> bytes(c) > 1)
                .forEach(c -> System.out.println(
                        c + " needs " + bytes(c) + " bytes"));

        String word = sign.split(" ")[0];
        System.out.println("First word: " + word);
        System.out.println("A café? " + word.equals("Café"));
    }
}
