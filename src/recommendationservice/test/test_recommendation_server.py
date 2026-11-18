
import grpc
import unittest
from types import SimpleNamespace
from unittest.mock import Mock, patch

import recommendation_server
import demo_pb2
from grpc_health.v1 import health_pb2


class TestRecommendationService(unittest.TestCase):

    def setUp(self):
        self.service = recommendation_server.RecommendationService()

    @patch("recommendation_server.product_catalog_stub", create=True)
    def test_list_recommendations_returns_catalog_products(self, mock_stub):
        mock_stub.ListProducts.return_value = SimpleNamespace(
            products=[
                SimpleNamespace(id="product-1"),
                SimpleNamespace(id="product-2"),
                SimpleNamespace(id="product-3"),
            ]
        )

        request = demo_pb2.ListRecommendationsRequest()

        response = self.service.ListRecommendations(request, Mock())

        self.assertEqual(len(response.product_ids), 3)
        self.assertSetEqual(
            set(response.product_ids),
            {"product-1", "product-2", "product-3"}
        )

    @patch("recommendation_server.product_catalog_stub", create=True)
    def test_list_recommendations_excludes_requested_products(self, mock_stub):
        mock_stub.ListProducts.return_value = SimpleNamespace(
            products=[
                SimpleNamespace(id="product-1"),
                SimpleNamespace(id="product-2"),
                SimpleNamespace(id="product-3"),
            ]
        )

        request = demo_pb2.ListRecommendationsRequest()
        request.product_ids.extend(["product-1"])

        response = self.service.ListRecommendations(request, Mock())

        self.assertNotIn("product-1", response.product_ids)
        self.assertSetEqual(
            set(response.product_ids),
            {"product-2", "product-3"}
        )

    @patch("recommendation_server.product_catalog_stub", create=True)
    def test_list_recommendations_returns_empty_when_all_products_excluded(
        self, mock_stub
    ):
        mock_stub.ListProducts.return_value = SimpleNamespace(
            products=[
                SimpleNamespace(id="product-1"),
                SimpleNamespace(id="product-2"),
            ]
        )

        request = demo_pb2.ListRecommendationsRequest()
        request.product_ids.extend(["product-1", "product-2"])

        response = self.service.ListRecommendations(request, Mock())

        self.assertEqual(len(response.product_ids), 0)

    @patch("recommendation_server.product_catalog_stub", create=True)
    def test_list_recommendations_returns_maximum_five_products(self, mock_stub):
        mock_stub.ListProducts.return_value = SimpleNamespace(
            products=[
                SimpleNamespace(id=f"product-{i}")
                for i in range(10)
            ]
        )

        request = demo_pb2.ListRecommendationsRequest()

        response = self.service.ListRecommendations(request, Mock())

        self.assertEqual(len(response.product_ids), 5)

    @patch("recommendation_server.product_catalog_stub", create=True)
    def test_list_recommendations_does_not_return_duplicates(self, mock_stub):
        mock_stub.ListProducts.return_value = SimpleNamespace(
            products=[
                SimpleNamespace(id="product-1"),
                SimpleNamespace(id="product-2"),
                SimpleNamespace(id="product-3"),
                SimpleNamespace(id="product-4"),
            ]
        )

        request = demo_pb2.ListRecommendationsRequest()

        response = self.service.ListRecommendations(request, Mock())

        self.assertEqual(
            len(response.product_ids),
            len(set(response.product_ids))
        )

    def test_check_returns_serving_status(self):
        request = health_pb2.HealthCheckRequest()

        response = self.service.Check(request, Mock())

        self.assertEqual(
            response.status,
            health_pb2.HealthCheckResponse.SERVING
        )

    def test_watch_returns_unimplemented_status(self):
        request = health_pb2.HealthCheckRequest()
        context = Mock()

        self.service.Watch(request, context)

        context.abort.assert_called_once_with(
            grpc.StatusCode.UNIMPLEMENTED,
            "Watch method is not implemented"
        )


if __name__ == "__main__":
    unittest.main()
