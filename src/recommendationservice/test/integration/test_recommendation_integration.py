"""Tests d'intégration du recommendationservice.

Deux vrais serveurs gRPC sont démarrés sur 127.0.0.1 (ports libres) :
  - un catalogue de produits de test (ProductCatalogService) ;
  - le recommendationservice, enregistré comme dans le bloc __main__.

Le recommendationservice interroge le catalogue via un vrai client gRPC
(product_catalog_stub), exactement comme en production, et les tests
l'appellent lui-même via un vrai client gRPC, comme le fait le frontend.

Exécution (depuis src/recommendationservice) :
    python -m pytest test/integration/test_recommendation_integration.py -v
"""

from concurrent import futures

import grpc
import pytest

import demo_pb2
import demo_pb2_grpc
from grpc_health.v1 import health_pb2
from grpc_health.v1 import health_pb2_grpc

import recommendation_server

CATALOG_IDS = [
    "OLJCESPC7Z", "66VCHSJNUP", "1YMWWN1N4O", "L9ECAV7KIM", "2ZYFJ3GM2N",
    "0PUK6V6EV0", "LS4PSXUNUM", "9SIQT8TOJO", "6E92ZMYYFZ",
]


class FakeProductCatalog(demo_pb2_grpc.ProductCatalogServiceServicer):
    """Catalogue de test dont on peut changer le contenu."""

    def __init__(self):
        self.ids = list(CATALOG_IDS)
        self.calls = 0

    def ListProducts(self, request, context):
        self.calls += 1
        return demo_pb2.ListProductsResponse(
            products=[demo_pb2.Product(id=i, name="Produit " + i) for i in self.ids]
        )


def start_server(register):
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=4))
    register(server)
    port = server.add_insecure_port("127.0.0.1:0")
    server.start()
    channel = grpc.insecure_channel(f"127.0.0.1:{port}")
    grpc.channel_ready_future(channel).result(timeout=5)
    return server, channel


@pytest.fixture
def env(monkeypatch):
    catalog = FakeProductCatalog()
    catalog_server, catalog_channel = start_server(
        lambda s: demo_pb2_grpc.add_ProductCatalogServiceServicer_to_server(catalog, s)
    )
    # Même câblage que dans __main__ : un vrai client gRPC vers le catalogue.
    monkeypatch.setattr(
        recommendation_server,
        "product_catalog_stub",
        demo_pb2_grpc.ProductCatalogServiceStub(catalog_channel),
        raising=False,
    )

    service = recommendation_server.RecommendationService()

    def register(server):
        demo_pb2_grpc.add_RecommendationServiceServicer_to_server(service, server)
        health_pb2_grpc.add_HealthServicer_to_server(service, server)

    reco_server, reco_channel = start_server(register)

    yield {
        "catalog": catalog,
        "catalog_server": catalog_server,
        "stub": demo_pb2_grpc.RecommendationServiceStub(reco_channel),
        "health": health_pb2_grpc.HealthStub(reco_channel),
    }

    reco_channel.close()
    reco_server.stop(grace=None)
    catalog_channel.close()
    catalog_server.stop(grace=None)


def test_recommendations_come_from_catalog(env):
    response = env["stub"].ListRecommendations(
        demo_pb2.ListRecommendationsRequest(user_id="user-42"), timeout=5
    )

    assert len(response.product_ids) == 5
    assert len(set(response.product_ids)) == 5
    assert set(response.product_ids) <= set(CATALOG_IDS)
    assert env["catalog"].calls == 1


def test_recommendations_exclude_products_already_viewed(env):
    viewed = ["OLJCESPC7Z", "66VCHSJNUP", "1YMWWN1N4O", "L9ECAV7KIM", "2ZYFJ3GM2N"]

    response = env["stub"].ListRecommendations(
        demo_pb2.ListRecommendationsRequest(user_id="user-42", product_ids=viewed), timeout=5
    )

    assert set(response.product_ids) == {"0PUK6V6EV0", "LS4PSXUNUM", "9SIQT8TOJO", "6E92ZMYYFZ"}


def test_small_catalog_returns_all_remaining_products(env):
    env["catalog"].ids = ["P1", "P2", "P3"]

    response = env["stub"].ListRecommendations(
        demo_pb2.ListRecommendationsRequest(product_ids=["P1"]), timeout=5
    )

    assert sorted(response.product_ids) == ["P2", "P3"]


def test_catalog_unavailable_returns_grpc_error(env):
    env["catalog_server"].stop(grace=None)

    with pytest.raises(grpc.RpcError) as error:
        env["stub"].ListRecommendations(demo_pb2.ListRecommendationsRequest(), timeout=5)

    assert error.value.code() != grpc.StatusCode.OK


def test_health_check_over_grpc(env):
    response = env["health"].Check(
        health_pb2.HealthCheckRequest(service="hipstershop.RecommendationService"), timeout=5
    )

    assert response.status == health_pb2.HealthCheckResponse.SERVING
