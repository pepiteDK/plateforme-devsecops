
using System;
using System.Collections.Generic;
using System.Threading;
using System.Threading.Tasks;
using Grpc.Core;
using Microsoft.Extensions.Caching.Distributed;
using Xunit;
using cartservice.cartstore;

namespace cartservice.tests
{
    [Trait("Category", "Unit")]
    public class RedisCartStoreTests
    {
        private readonly FakeDistributedCache _cache;
        private readonly RedisCartStore _store;

        public RedisCartStoreTests()
        {
            _cache = new FakeDistributedCache();
            _store = new RedisCartStore(_cache);
        }

        [Fact]
        public async Task AddItemAsync_NewCart_CreatesCartWithItem()
        {
            await _store.AddItemAsync("user1", "product1", 2);

            var cart = await _store.GetCartAsync("user1");

            Assert.Equal("user1", cart.UserId);
            Assert.Single(cart.Items);
            Assert.Equal("product1", cart.Items[0].ProductId);
            Assert.Equal(2, cart.Items[0].Quantity);
        }

        [Fact]
        public async Task AddItemAsync_NewProduct_AddsItemToExistingCart()
        {
            await _store.AddItemAsync("user1", "product1", 2);
            await _store.AddItemAsync("user1", "product2", 3);

            var cart = await _store.GetCartAsync("user1");

            Assert.Equal(2, cart.Items.Count);
            Assert.Equal(2, cart.Items[0].Quantity);
            Assert.Equal(3, cart.Items[1].Quantity);
        }

        [Fact]
        public async Task AddItemAsync_ExistingProduct_IncreasesQuantity()
        {
            await _store.AddItemAsync("user1", "product1", 2);
            await _store.AddItemAsync("user1", "product1", 3);

            var cart = await _store.GetCartAsync("user1");

            Assert.Single(cart.Items);
            Assert.Equal(5, cart.Items[0].Quantity);
        }

        [Fact]
        public async Task GetCartAsync_ExistingCart_ReturnsCart()
        {
            await _store.AddItemAsync("user1", "product1", 4);

            var cart = await _store.GetCartAsync("user1");

            Assert.Equal("user1", cart.UserId);
            Assert.Single(cart.Items);
            Assert.Equal("product1", cart.Items[0].ProductId);
            Assert.Equal(4, cart.Items[0].Quantity);
        }

        [Fact]
        public async Task GetCartAsync_MissingCart_ReturnsEmptyCart()
        {
            var cart = await _store.GetCartAsync("unknown-user");

            Assert.NotNull(cart);
            Assert.Empty(cart.Items);
        }

        [Fact]
        public async Task EmptyCartAsync_ExistingCart_ClearsItems()
        {
            await _store.AddItemAsync("user1", "product1", 2);
            await _store.AddItemAsync("user1", "product2", 3);

            await _store.EmptyCartAsync("user1");

            var cart = await _store.GetCartAsync("user1");

            Assert.Empty(cart.Items);
        }

        [Fact]
        public async Task AddItemAsync_CacheThrows_ThrowsRpcException()
        {
            _cache.ThrowOnGet = true;

            var exception = await Assert.ThrowsAsync<RpcException>(
                () => _store.AddItemAsync("user1", "product1", 1));

            Assert.Equal(StatusCode.FailedPrecondition, exception.StatusCode);
        }

        [Fact]
        public async Task AddItemAsync_CacheSetThrows_ThrowsRpcException()
        {
            _cache.ThrowOnSet = true;

            var exception = await Assert.ThrowsAsync<RpcException>(
                () => _store.AddItemAsync("user1", "product1", 1));

            Assert.Equal(StatusCode.FailedPrecondition, exception.StatusCode);
        }

        [Fact]
        public async Task GetCartAsync_CacheThrows_ThrowsRpcException()
        {
            _cache.ThrowOnGet = true;

            var exception = await Assert.ThrowsAsync<RpcException>(
                () => _store.GetCartAsync("user1"));

            Assert.Equal(StatusCode.FailedPrecondition, exception.StatusCode);
        }

        [Fact]
        public async Task EmptyCartAsync_CacheSetThrows_ThrowsRpcException()
        {
            _cache.ThrowOnSet = true;

            var exception = await Assert.ThrowsAsync<RpcException>(
                () => _store.EmptyCartAsync("user1"));

            Assert.Equal(StatusCode.FailedPrecondition, exception.StatusCode);
        }

        [Fact]
        public void Ping_ReturnsTrue()
        {
            Assert.True(_store.Ping());
        }

        private class FakeDistributedCache : IDistributedCache
        {
            private readonly Dictionary<string, byte[]> _data = new();

            public bool ThrowOnGet { get; set; }
            public bool ThrowOnSet { get; set; }

            public byte[] Get(string key)
            {
                if (ThrowOnGet)
                    throw new Exception("Cache access error");

                return _data.TryGetValue(key, out var value) ? value : null;
            }

            public Task<byte[]> GetAsync(
                string key,
                CancellationToken token = default)
            {
                return Task.FromResult(Get(key));
            }

            public void Set(
                string key,
                byte[] value,
                DistributedCacheEntryOptions options)
            {
                if (ThrowOnSet)
                    throw new Exception("Cache write error");

                _data[key] = value;
            }

            public Task SetAsync(
                string key,
                byte[] value,
                DistributedCacheEntryOptions options,
                CancellationToken token = default)
            {
                Set(key, value, options);
                return Task.CompletedTask;
            }

            public void Refresh(string key)
            {
            }

            public Task RefreshAsync(
                string key,
                CancellationToken token = default)
            {
                return Task.CompletedTask;
            }

            public void Remove(string key)
            {
                _data.Remove(key);
            }

            public Task RemoveAsync(
                string key,
                CancellationToken token = default)
            {
                Remove(key);
                return Task.CompletedTask;
            }
        }
    }
}
