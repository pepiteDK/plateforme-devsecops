"""Tests d'intégration de l'emailservice.

Le service est exposé par un vrai serveur gRPC, enregistré comme dans
start() (EmailService + Health en mode « dummy »), sur 127.0.0.1 et un port
libre, puis appelé par un vrai client gRPC, comme le fait le checkoutservice.
start() n'est pas appelée directement car elle bloque indéfiniment et écoute
sur [::], indisponible dans les conteneurs Docker sans IPv6.

On vérifie aussi que le vrai template templates/confirmation.html s'affiche
correctement avec une vraie commande protobuf.

Exécution (depuis src/emailservice) :
    python -m pytest test/integration/test_email_integration.py -v
"""

from concurrent import futures

import grpc
import pytest

import demo_pb2
import demo_pb2_grpc
from grpc_health.v1 import health_pb2
from grpc_health.v1 import health_pb2_grpc

import email_server


@pytest.fixture(scope="module")
def channel():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=4))
    service = email_server.DummyEmailService()
    demo_pb2_grpc.add_EmailServiceServicer_to_server(service, server)
    health_pb2_grpc.add_HealthServicer_to_server(service, server)
    port = server.add_insecure_port("127.0.0.1:0")
    server.start()

    chan = grpc.insecure_channel(f"127.0.0.1:{port}")
    grpc.channel_ready_future(chan).result(timeout=5)
    yield chan

    chan.close()
    server.stop(grace=None)


def sample_order():
    return demo_pb2.OrderResult(
        order_id="commande-001",
        shipping_tracking_id="SN-123-456",
        shipping_cost=demo_pb2.Money(currency_code="EUR", units=8, nanos=990000000),
        shipping_address=demo_pb2.Address(
            street_address="1 Avenue Cheikh Anta Diop",
            city="Dakar",
            country="Senegal",
            zip_code=10700,
        ),
        items=[
            demo_pb2.OrderItem(
                item=demo_pb2.CartItem(product_id="OLJCESPC7Z", quantity=2),
                cost=demo_pb2.Money(currency_code="EUR", units=10, nanos=500000000),
            )
        ],
    )


def test_send_order_confirmation_over_grpc(channel):
    stub = demo_pb2_grpc.EmailServiceStub(channel)

    response = stub.SendOrderConfirmation(
        demo_pb2.SendOrderConfirmationRequest(email="client@example.com", order=sample_order()),
        timeout=5,
    )

    assert isinstance(response, demo_pb2.Empty)


def test_health_check_over_grpc(channel):
    stub = health_pb2_grpc.HealthStub(channel)

    response = stub.Check(health_pb2.HealthCheckRequest(service="hipstershop.EmailService"), timeout=5)

    assert response.status == health_pb2.HealthCheckResponse.SERVING


def test_health_watch_is_unimplemented_over_grpc(channel):
    stub = health_pb2_grpc.HealthStub(channel)

    with pytest.raises(grpc.RpcError) as error:
        next(stub.Watch(health_pb2.HealthCheckRequest(), timeout=5))

    assert error.value.code() == grpc.StatusCode.UNIMPLEMENTED


def test_confirmation_template_renders_real_order():
    html = email_server.template.render(order=sample_order())

    assert "commande-001" in html
    assert "SN-123-456" in html
    assert "Dakar" in html
    assert "OLJCESPC7Z" in html
    assert "10.50 EUR" in html
    assert "8. 99 EUR" in html
