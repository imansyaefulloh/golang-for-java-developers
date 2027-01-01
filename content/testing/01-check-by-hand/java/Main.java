public class Main {
    /** Tells whether a text looks like a tracking number. */
    static boolean valid(String number) {
        return number.matches("RSI[0-9]{9}");
    }

    static boolean failed;

    static void check(String number, boolean want) {
        boolean got = valid(number);
        if (got != want) {
            System.out.printf(
                    "WRONG valid(\"%s\") = %b, want %b%n",
                    number, got, want);
            failed = true;
            return;
        }
        System.out.printf("ok    valid(\"%s\") = %b%n",
                number, got);
    }

    public static void main(String[] args) {
        check("RSI123456782", true);
        check("ABC123456782", false);
        check("RSI1234", false);
        check("RSI12345678x", false);
        if (failed) System.exit(1);
        System.out.println("all checks passed");
    }
}
