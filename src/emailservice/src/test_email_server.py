
from types import SimpleNamespace
from unittest.mock import Mock

import grpc

import demo_pb2
from grpc_health.v1 import health_pb2

from email_server import DummyEmailService


def test_check_returns_serving():
    service = DummyEmailService()

    response = service.Check(None, None)

    assert response.status == health_pb2.HealthCheckResponse.SERVING


def test_watch_returns_unimplemented():
    service = DummyEmailService()
    context = Mock()

    service.Watch(None, context)

    context.abort.assert_called_once_with(
        grpc.StatusCode.UNIMPLEMENTED,
        'Method not implemented'
    )


def test_send_order_confirmation_returns_empty():
    service = DummyEmailService()
    request = SimpleNamespace(email="test@example.com")
    context = Mock()

    response = service.SendOrderConfirmation(request, context)

    assert isinstance(response, demo_pb2.Empty)
