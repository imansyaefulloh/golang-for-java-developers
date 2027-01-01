interface Tracker {
    String status(String number);
}

interface Sender {
    void send(String text);
}

class Notice {
    /** Sends the status of a parcel to its customer. */
    static void tell(Tracker t, Sender s, String number) {
        s.send(number + ": " + t.status(number));
    }
}
