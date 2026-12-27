package com.example.shortener;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.header;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

import java.time.OffsetDateTime;
import java.util.Optional;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.http.MediaType;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;

@WebMvcTest(LinkController.class)
class LinkControllerTest {
    @Autowired MockMvc mvc;
    @MockitoBean LinkStore store;

    private final Link link = new Link("k3X9aQz", "https://go.dev/doc", OffsetDateTime.now(), 1);

    @Test
    void shortens() throws Exception {
        when(store.add(anyString(), any())).thenReturn(Optional.of(link));
        mvc.perform(post("/api/links").contentType(MediaType.APPLICATION_JSON)
                .content("{\"url\": \"https://go.dev/doc\"}"))
            .andExpect(status().isCreated())
            .andExpect(header().string("Location", "http://localhost:8080/k3X9aQz"))
            .andExpect(jsonPath("$.code").value("k3X9aQz"));
    }

    // region follows
    @Test
    void follows() throws Exception {
        when(store.visit("k3X9aQz")).thenReturn(Optional.of(link));
        mvc.perform(get("/k3X9aQz"))
            .andExpect(status().isFound())
            .andExpect(header().string("Location", "https://go.dev/doc"));
    }
    // endregion

    @Test
    void refusesOtherUrls() throws Exception {
        mvc.perform(post("/api/links").contentType(MediaType.APPLICATION_JSON)
                .content("{\"url\": \"javascript:alert(1)\"}"))
            .andExpect(status().isUnprocessableContent())
            .andExpect(jsonPath("$.detail").value("url must start with http:// or https://"));
    }

    @Test
    void unknownCode() throws Exception {
        when(store.get("missing")).thenReturn(Optional.empty());
        mvc.perform(get("/api/links/missing"))
            .andExpect(status().isNotFound())
            .andExpect(jsonPath("$.detail").value("there is no such link"));
    }
}
