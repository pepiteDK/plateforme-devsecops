using System.Threading.Tasks;
using cartservice.cartstore;
using cartservice.services;
using Hipstershop;
using Xunit;

namespace cartservice.tests
{
    [Trait("Category", "Unit")]
    public class CartServiceUnitTests
    {
        [Fact]
        public async Task AddItem_DelegatesRequestToCartStore()
        {
            var fakeStore = new FakeCartStore();
            var service = new cartservice.services.CartService(fakeStore);

            var request = new AddItemRequest
            {
                UserId = "user-123",
                Item = new CartItem
                {
                    ProductId = "product-456",
                    Quantity = 2
                }
            };

            var result = await service.AddItem(request, null);

            Assert.NotNull(result);
            Assert.Equal(1, fakeStore.AddItemCalls);
            Assert.Equal("user-123", fakeStore.LastUserId);
            Assert.Equal("product-456", fakeStore.LastProductId);
            Assert.Equal(2, fakeStore.LastQuantity);
        }

        [Fact]
        public async Task GetCart_DelegatesToCartStoreAndReturnsCart()
        {
            var expectedCart = new Cart
            {
                UserId = "user-123"
            };

            expectedCart.Items.Add(new CartItem
            {
                ProductId = "product-456",
                Quantity = 3
            });

            var fakeStore = new FakeCartStore
            {
                CartToReturn = expectedCart
            };

            var service = new cartservice.services.CartService(fakeStore);

            var result = await service.GetCart(
                new GetCartRequest { UserId = "user-123" },
                null
            );

            Assert.Same(expectedCart, result);
            Assert.Equal("user-123", fakeStore.LastUserId);
        }

        [Fact]
        public async Task EmptyCart_DelegatesToCartStore()
        {
            var fakeStore = new FakeCartStore();
            var service = new cartservice.services.CartService(fakeStore);

            var result = await service.EmptyCart(
                new EmptyCartRequest { UserId = "user-123" },
                null
            );

            Assert.NotNull(result);
            Assert.Equal(1, fakeStore.EmptyCartCalls);
            Assert.Equal("user-123", fakeStore.LastUserId);
        }

        private sealed class FakeCartStore : ICartStore
        {
            public string LastUserId { get; private set; }
            public string LastProductId { get; private set; }
            public int LastQuantity { get; private set; }

            public int AddItemCalls { get; private set; }
            public int EmptyCartCalls { get; private set; }

            public Cart CartToReturn { get; set; } = new Cart();

            public Task AddItemAsync(string userId, string productId, int quantity)
            {
                AddItemCalls++;
                LastUserId = userId;
                LastProductId = productId;
                LastQuantity = quantity;

                return Task.CompletedTask;
            }

            public Task EmptyCartAsync(string userId)
            {
                EmptyCartCalls++;
                LastUserId = userId;

                return Task.CompletedTask;
            }

            public Task<Cart> GetCartAsync(string userId)
            {
                LastUserId = userId;

                return Task.FromResult(CartToReturn);
            }

            public bool Ping()
            {
                return true;
            }
        }
    }
}