"""Tests d'intégration du loadgenerator.

Le vrai scénario Locust (locustfile.WebsiteUser et son UserBehavior) est
exécuté par le moteur Locust, en mode bibliothèque et sans interface, contre
un faux frontend HTTP démarré sur 127.0.0.1 (port libre). Le faux frontend
enregistre chaque requête reçue, ce qui permet de vérifier le trafic réel
généré : routes appelées, méthodes HTTP et données de formulaire envoyées.

Exécution (depuis src/loadgenerator) :
    python -m pytest test/integration/test_locust_integration.py -v
"""

import re
from urllib.parse import parse_qs

import gevent
import pytest
from gevent.pywsgi import WSGIServer
from locust import constant
from locust.env import Environment

import locustfile

RUN_SECONDS = 4
PRODUCT_PATH = re.compile(r"^/product/[0-9A-Z]{10}$")


class FakeFrontend:
    """Application WSGI qui répond 200 à tout et garde la trace des requêtes."""

    def __init__(self):
        self.requests = []

    def __call__(self, environ, start_response):
        length = int(environ.get("CONTENT_LENGTH") or 0)
        body = environ["wsgi.input"].read(length).decode() if length else ""
        self.requests.append((environ["REQUEST_METHOD"], environ["PATH_INFO"], parse_qs(body)))
        start_response("200 OK", [("Content-Type", "text/html")])
        return [b"<html>ok</html>"]

    def calls(self, method, path):
        return [form for m, p, form in self.requests if m == method and p == path]


@pytest.fixture(scope="module")
def load_test():
    frontend = FakeFrontend()
    server = WSGIServer(("127.0.0.1", 0), frontend, log=None)
    server.start()

    # Même scénario que WebsiteUser, sans attente entre les tâches pour que
    # le test reste court.
    class FastWebsiteUser(locustfile.WebsiteUser):
        host = f"http://127.0.0.1:{server.server_port}"
        wait_time = constant(0)

    env = Environment(user_classes=[FastWebsiteUser])
    runner = env.create_local_runner()
    runner.start(3, spawn_rate=10)
    gevent.sleep(RUN_SECONDS)
    runner.quit()

    yield frontend, env.stats

    server.stop()


def test_scenario_generates_traffic_without_failures(load_test):
    frontend, stats = load_test

    assert stats.total.num_requests > 20
    assert stats.total.num_failures == 0
    # Toutes les requêtes comptées par Locust ont bien atteint le frontend
    # (quelques requêtes en vol à l'arrêt peuvent ne pas être comptées).
    assert len(frontend.requests) >= stats.total.num_requests


def test_each_user_starts_on_home_page(load_test):
    frontend, _ = load_test

    assert len(frontend.calls("GET", "/")) >= 3


def test_product_pages_use_catalog_ids(load_test):
    frontend, _ = load_test

    product_paths = [p for m, p, _ in frontend.requests if m == "GET" and p.startswith("/product/")]
    assert product_paths, "aucune page produit visitée"
    for path in product_paths:
        assert PRODUCT_PATH.match(path), path
        assert path.split("/")[-1] in locustfile.products


def test_add_to_cart_posts_valid_form(load_test):
    frontend, _ = load_test

    forms = frontend.calls("POST", "/cart")
    assert forms, "aucun ajout au panier"
    for form in forms:
        assert form["product_id"][0] in locustfile.products
        assert 1 <= int(form["quantity"][0]) <= 10


def test_set_currency_posts_supported_currency(load_test):
    frontend, _ = load_test

    forms = frontend.calls("POST", "/setCurrency")
    assert forms, "aucun changement de devise"
    for form in forms:
        assert form["currency_code"][0] in {"EUR", "USD", "JPY", "CAD", "GBP", "TRY"}


def test_checkout_posts_complete_order_form(load_test):
    frontend, _ = load_test

    forms = frontend.calls("POST", "/cart/checkout")
    assert forms, "aucune commande passée"
    expected_fields = {
        "email", "street_address", "zip_code", "city", "state", "country",
        "credit_card_number", "credit_card_expiration_month",
        "credit_card_expiration_year", "credit_card_cvv",
    }
    for form in forms:
        assert expected_fields <= set(form)
        assert form["credit_card_number"][0].startswith("4")  # carte VISA
