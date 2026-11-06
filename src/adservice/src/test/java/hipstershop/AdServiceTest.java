package hipstershop;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import hipstershop.Demo.AdRequest;
import hipstershop.Demo.AdResponse;
import io.grpc.ManagedChannel;
import io.grpc.Server;
import io.grpc.inprocess.InProcessChannelBuilder;
import io.grpc.inprocess.InProcessServerBuilder;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

class AdServiceTest {

  private Server server;
  private ManagedChannel channel;
  private AdServiceGrpc.AdServiceBlockingStub blockingStub;

  @BeforeEach
  void setUp() throws Exception {
    String serverName = InProcessServerBuilder.generateName();

    server =
        InProcessServerBuilder.forName(serverName)
            .directExecutor()
            .addService(new AdService.AdServiceImpl())
            .build()
            .start();

    channel = InProcessChannelBuilder.forName(serverName).directExecutor().build();

    blockingStub = AdServiceGrpc.newBlockingStub(channel);
  }

  @AfterEach
  void tearDown() {
    if (channel != null) {
      channel.shutdownNow();
    }

    if (server != null) {
      server.shutdownNow();
    }
  }

  @Test
  void getAdsWithClothingCategoryReturnsTankTop() {
    AdRequest request = AdRequest.newBuilder().addContextKeys("clothing").build();

    AdResponse response = blockingStub.getAds(request);

    assertEquals(1, response.getAdsCount());
    assertEquals("/product/66VCHSJNUP", response.getAds(0).getRedirectUrl());
  }

  @Test
  void getAdsWithKitchenCategoryReturnsTwoAds() {
    AdRequest request = AdRequest.newBuilder().addContextKeys("kitchen").build();

    AdResponse response = blockingStub.getAds(request);

    assertEquals(2, response.getAdsCount());

    assertTrue(
        response.getAdsList().stream()
            .anyMatch(ad -> ad.getRedirectUrl().equals("/product/9SIQT8TOJO")));

    assertTrue(
        response.getAdsList().stream()
            .anyMatch(ad -> ad.getRedirectUrl().equals("/product/6E92ZMYYFZ")));
  }

  @Test
  void getAdsWithUnknownCategoryReturnsRandomAds() {
    AdRequest request = AdRequest.newBuilder().addContextKeys("unknown-category").build();

    AdResponse response = blockingStub.getAds(request);

    assertEquals(2, response.getAdsCount());
  }

  @Test
  void getAdsWithoutCategoryReturnsRandomAds() {
    AdRequest request = AdRequest.newBuilder().build();

    AdResponse response = blockingStub.getAds(request);

    assertEquals(2, response.getAdsCount());
  }
}
