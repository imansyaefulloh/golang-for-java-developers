import java.util.List;

record Celsius(double degrees) {
    double fahrenheit() {
        return degrees * 9 / 5 + 32;
    }

    Celsius plus(double more) {
        return new Celsius(degrees + more);
    }
}

class Thermostat {
    private final String room;
    private Celsius target;

    Thermostat(String room, double degrees) {
        this.room = room;
        this.target = new Celsius(degrees);
    }

    void warmer(double by) {
        target = target.plus(by);
    }

    void show() {
        System.out.printf("%s: %.1f °C or %.1f °F%n",
                room, target.degrees(), target.fahrenheit());
    }
}

public class Main {
    public static void main(String[] args) {
        var home = List.of(
                new Thermostat("Kitchen", 19),
                new Thermostat("Bath", 22));
        home.forEach(thermostat -> thermostat.warmer(1.5));
        home.forEach(Thermostat::show);
    }
}
