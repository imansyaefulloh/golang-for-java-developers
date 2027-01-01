package com.example.resi;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

import java.io.IOException;
import org.assertj.core.api.Assertions;
import org.junit.jupiter.api.Test;

class NoticeTest {
    private final Tracker tracker = mock(Tracker.class);
    private final Sender sender = mock(Sender.class);

    // region mocks
    @Test
    void tellsTheCustomer() throws Exception {
        when(tracker.track("RSI123456782")).thenReturn("delivered");

        new Notice(tracker, sender).update("RSI123456782", "0812");

        verify(sender).send("0812", "Your parcel RSI123456782: delivered");
    }
    // endregion

    @Test
    void sendsNothingWithoutCourier() throws Exception {
        when(tracker.track(any())).thenThrow(new IOException("out of service"));

        Assertions.assertThatThrownBy(() -> new Notice(tracker, sender).update("RSI123456782", "0812"))
                .isInstanceOf(IOException.class);
        verify(sender, never()).send(any(), any());
    }
}
