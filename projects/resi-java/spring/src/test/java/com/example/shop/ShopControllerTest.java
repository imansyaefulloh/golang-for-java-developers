package com.example.shop;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.never;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.redirectedUrl;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.time.Clock;
import java.time.Instant;
import java.util.List;
import org.hamcrest.Matchers;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

// region escape
@WebMvcTest(ShopController.class)
class ShopControllerTest {
    @Autowired
    MockMvc mvc;

    @MockitoBean
    ShipmentStore store;

    @MockitoBean
    Courier courier;

    @MockitoBean
    Clock clock;

    @Test
    void escapesNames() throws Exception {
        when(store.all()).thenReturn(List.of(sent("<b>Sari</b>")));
        mvc.perform(get("/"))
                .andExpect(status().isOk())
                .andExpect(content().string(Matchers.containsString("&lt;b&gt;Sari")));
    }
    // endregion

    @Test
    void savesWhatTheCourierTook() throws Exception {
        when(courier.create("Sari")).thenReturn("RSI123456782");
        when(clock.instant()).thenReturn(Instant.parse("2027-01-04T02:00:00Z"));
        mvc.perform(post("/parcels").param("name", "Sari")).andExpect(redirectedUrl("/"));
        verify(store).add(sent("Sari"));
    }

    @Test
    void savesNothingWithoutACourier() {
        when(courier.create("Sari")).thenThrow(new IllegalStateException("no answer"));
        assertThat(org.assertj.core.api.Assertions.catchThrowable(
                () -> mvc.perform(post("/parcels").param("name", "Sari")))).isNotNull();
        verify(store, never()).add(any());
    }

    // region late
    @Test
    void showsLateParcelsInBandungTime() throws Exception {
        when(store.all()).thenReturn(List.of(sent("Sari"))); // on 4 January at 9:00
        when(clock.instant()).thenReturn(Instant.parse("2027-01-07T16:59:00Z"));
        mvc.perform(get("/late")).andExpect(content().string(Matchers.not(Matchers.containsString("Sari"))));
        when(clock.instant()).thenReturn(Instant.parse("2027-01-07T17:00:00Z")); // midnight in Bandung
        mvc.perform(get("/late")).andExpect(content().string(Matchers.containsString("Sari")));
    }
    // endregion

    private static Shipment sent(String name) {
        return new Shipment("RSI123456782", name, "announced", Instant.parse("2027-01-04T02:00:00Z"));
    }
}
