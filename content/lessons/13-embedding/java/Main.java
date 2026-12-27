class Device {
    protected final String name;
    private int hours;

    Device(String name) {
        this.name = name;
    }

    void use(int hours) {
        this.hours += hours;
    }

    String status() {
        return name + ", used " + hours + " hours";
    }
}

class CoffeeMachine extends Device {
    private int cups;

    CoffeeMachine(String name) {
        super(name);
    }

    void brew() {
        cups++;
        use(1);
    }

    @Override
    String status() {
        return super.status() + ", " + cups + " cups";
    }
}

public class Main {
    public static void main(String[] args) {
        var machine = new CoffeeMachine("Barista");
        machine.brew();
        machine.brew();
        machine.use(3);

        System.out.println(machine.name);
        System.out.println(machine.status());
    }
}
