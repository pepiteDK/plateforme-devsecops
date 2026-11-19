
package hipstershop;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

import hipstershop.Demo.Ad;
import io.grpc.ManagedChannel;
import io.grpc.Server;
import io.grpc.inprocess.InProcessChannelBuilder;
import io.grpc.inprocess.InProcessServerBuilder;
import java.io.IOException;
import java.util.List;
import java.util.concurrent.TimeUnit;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

class AdServiceClientTest {

    private Server server;
    private ManagedChannel channel;
    private AdServiceClient client;

    @BeforeEach
    void setUp() throws IOException {
        String serverName = InProcessServerBuilder.generateName();

        server = InProcessServerBuilder.forName(serverName)
                .directExecutor()
                .addService(new AdService.AdServiceImpl())
                .build()
                .start();

        channel = InProcessChannelBuilder.forName(serverName)
                .directExecutor()
                .build();

        client = new AdServiceClient(channel);
    }

    @AfterEach
    void tearDown() throws InterruptedException {
        if (client != null) {
            client.shutdown();
        }

        if (server != null) {
            server.shutdown().awaitTermination(5, TimeUnit.SECONDS);
        }
    }

    @Test
    void shouldRetrieveAdsForKitchenCategory() {
        List<Ad> ads = client.getAds("kitchen");

        assertEquals(2, ads.size());
        assertTrue(ads.stream()
                .anyMatch(ad -> ad.getText().contains("Bamboo glass jar")));
        assertTrue(ads.stream()
                .anyMatch(ad -> ad.getText().contains("Mug")));
    }

    @Test
    void shouldRetrieveAdsForClothingCategory() {
        List<Ad> ads = client.getAds("clothing");

        assertEquals(1, ads.size());
        assertTrue(ads.get(0).getText().contains("Tank top"));
    }

    @Test
    void shouldReturnRandomAdsForUnknownCategory() {
        List<Ad> ads = client.getAds("unknown-category");

        assertFalse(ads.isEmpty());
    }

    @Test
    void shouldReturnAdsWhenCategoryIsEmpty() {
        List<Ad> ads = client.getAds("");

        assertFalse(ads.isEmpty());
    }
}
