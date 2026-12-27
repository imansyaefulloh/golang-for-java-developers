public class Main {
    public static void main(String[] args) {
        int meters = 12500;
        int minutes = 165;
        int breaks = 0;
        String note = "";

        double km = meters / 1000.0;
        double hours = minutes / 60.0;
        System.out.printf("Distance: %.1f km%n", km);
        System.out.printf("Time: %.2f h%n", hours);
        System.out.printf("Speed: %.1f km/h%n", km / hours);

        System.out.println("Full kilometers: " + (int) km);
        System.out.println("Breaks: " + breaks);
        System.out.printf("Note: \"%s\"%n", note);
    }
}
