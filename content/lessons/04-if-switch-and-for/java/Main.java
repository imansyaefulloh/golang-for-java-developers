public class Main {
    static String menu(int hour) {
        if (hour < 8 || hour >= 20) return "closed";
        if (hour < 12) return "breakfast";
        return hour < 15 ? "lunch" : "cake";
    }

    public static void main(String[] args) {
        for (int hour = 6; hour <= 22; hour += 4) {
            System.out.println(hour + ":00 " + menu(hour));
        }

        String day = "Sunday";
        System.out.println(day + switch (day) {
            case "Saturday", "Sunday" -> " has live music";
            default -> " is quiet";
        });

        int guests = 18;
        int tables = 0;
        while (guests >= 4) {
            guests -= 4;
            tables++;
        }
        System.out.println("Full tables: " + tables);
        int rest = 4 - guests;
        if (rest < 4) {
            System.out.println("Free seats at one: " + rest);
        }
    }
}
