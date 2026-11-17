from unittest.mock import Mock, patch

import locustfile


def test_index():
    user = Mock()
    locustfile.index(user)
    user.client.get.assert_called_once_with("/")


@patch("locustfile.random.choice", return_value="EUR")
def test_set_currency(mock_choice):
    user = Mock()
    locustfile.setCurrency(user)
    user.client.post.assert_called_once_with(
        "/setCurrency", {"currency_code": "EUR"}
    )


@patch("locustfile.random.choice", return_value="0PUK6V6EV0")
def test_browse_product(mock_choice):
    user = Mock()
    locustfile.browseProduct(user)
    user.client.get.assert_called_once_with("/product/0PUK6V6EV0")


def test_view_cart():
    user = Mock()
    locustfile.viewCart(user)
    user.client.get.assert_called_once_with("/cart")


@patch("locustfile.random.randint", return_value=3)
@patch("locustfile.random.choice", return_value="0PUK6V6EV0")
def test_add_to_cart(mock_choice, mock_randint):
    user = Mock()
    locustfile.addToCart(user)

    user.client.get.assert_called_once_with("/product/0PUK6V6EV0")
    user.client.post.assert_called_once_with(
        "/cart",
        {"product_id": "0PUK6V6EV0", "quantity": 3},
    )


def test_empty_cart():
    user = Mock()
    locustfile.empty_cart(user)
    user.client.post.assert_called_once_with("/cart/empty")


@patch("locustfile.fake")
@patch("locustfile.random.randint")
@patch("locustfile.addToCart")
def test_checkout(mock_add_to_cart, mock_randint, mock_fake):
    user = Mock()

    mock_fake.email.return_value = "test@example.com"
    mock_fake.street_address.return_value = "10 Test Street"
    mock_fake.zipcode.return_value = "12345"
    mock_fake.city.return_value = "Dakar"
    mock_fake.state_abbr.return_value = "CA"
    mock_fake.country.return_value = "Senegal"
    mock_fake.credit_card_number.return_value = "4111111111111111"

    mock_randint.side_effect = [6, 2030, 123]

    with patch("locustfile.datetime") as mock_datetime:
        mock_datetime.datetime.now.return_value.year = 2026
        locustfile.checkout(user)

    mock_add_to_cart.assert_called_once_with(user)
    user.client.post.assert_called_once()

    args, kwargs = user.client.post.call_args
    assert args[0] == "/cart/checkout"
    assert args[1]["email"] == "test@example.com"
    assert args[1]["city"] == "Dakar"
    assert args[1]["credit_card_expiration_month"] == 6
    assert args[1]["credit_card_expiration_year"] == 2030
    assert args[1]["credit_card_cvv"] == "123"


def test_logout():
    user = Mock()
    locustfile.logout(user)
    user.client.get.assert_called_once_with("/logout")
