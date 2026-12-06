
// Copyright 2018 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

using System;
using System.Threading.Tasks;
using Grpc.Net.Client;
using Hipstershop;
using Microsoft.AspNetCore.Hosting;
using Microsoft.AspNetCore.TestHost;
using Microsoft.Extensions.Hosting;
using Xunit;
using static Hipstershop.CartService;

namespace cartservice.tests
{
    [Trait("Category", "Integration")]
    public class CartServiceTests
    {
        private readonly IHostBuilder _host;

        public CartServiceTests()
        {
            _host = new HostBuilder().ConfigureWebHost(webBuilder =>
            {
                webBuilder
                    .UseStartup<Startup>()
                    .UseTestServer();
            });
        }

        [Fact]
        public async Task GetItem_NoAddItemBefore_EmptyCartReturned()
        {
            using var server = await _host.StartAsync();
            var httpClient = server.GetTestClient();

            string userId = Guid.NewGuid().ToString();

            var channel = GrpcChannel.ForAddress(
                httpClient.BaseAddress,
                new GrpcChannelOptions { HttpClient = httpClient });

            var cartClient = new CartServiceClient(channel);

            var request = new GetCartRequest
            {
                UserId = userId,
            };

            var cart = await cartClient.GetCartAsync(request);

            Assert.NotNull(cart);
            Assert.Equal(new Cart(), cart);

            channel.Dispose();
        }

        [Fact]
        public async Task AddItem_ItemExists_Updated()
        {
            using var server = await _host.StartAsync();
            var httpClient = server.GetTestClient();

            string userId = Guid.NewGuid().ToString();

            var channel = GrpcChannel.ForAddress(
                httpClient.BaseAddress,
                new GrpcChannelOptions { HttpClient = httpClient });

            var client = new CartServiceClient(channel);

            var request = new AddItemRequest
            {
                UserId = userId,
                Item = new CartItem
                {
                    ProductId = "1",
                    Quantity = 1
                }
            };

            await client.AddItemAsync(request);
            await client.AddItemAsync(request);

            var getCartRequest = new GetCartRequest
            {
                UserId = userId
            };

            var cart = await client.GetCartAsync(getCartRequest);

            Assert.NotNull(cart);
            Assert.Equal(userId, cart.UserId);
            Assert.Single(cart.Items);
            Assert.Equal(2, cart.Items[0].Quantity);

            await client.EmptyCartAsync(
                new EmptyCartRequest { UserId = userId });

            channel.Dispose();
        }

        [Fact]
        public async Task AddItem_New_Inserted()
        {
            using var server = await _host.StartAsync();
            var httpClient = server.GetTestClient();

            string userId = Guid.NewGuid().ToString();

            var channel = GrpcChannel.ForAddress(
                httpClient.BaseAddress,
                new GrpcChannelOptions { HttpClient = httpClient });

            var client = new CartServiceClient(channel);

            var request = new AddItemRequest
            {
                UserId = userId,
                Item = new CartItem
                {
                    ProductId = "1",
                    Quantity = 1
                }
            };

            await client.AddItemAsync(request);

            var getCartRequest = new GetCartRequest
            {
                UserId = userId
            };

            var cart = await client.GetCartAsync(getCartRequest);

            Assert.NotNull(cart);
            Assert.Equal(userId, cart.UserId);
            Assert.Single(cart.Items);

            await client.EmptyCartAsync(
                new EmptyCartRequest { UserId = userId });

            cart = await client.GetCartAsync(getCartRequest);

            Assert.Empty(cart.Items);

            channel.Dispose();
        }

        [Fact]
        public async Task MultipleUsersAndProducts_CartsAreIsolated()
        {
            using var server = await _host.StartAsync();
            var httpClient = server.GetTestClient();

            var channel = GrpcChannel.ForAddress(
                httpClient.BaseAddress,
                new GrpcChannelOptions { HttpClient = httpClient });

            var client = new CartServiceClient(channel);

            string user1 = Guid.NewGuid().ToString();
            string user2 = Guid.NewGuid().ToString();

            await client.AddItemAsync(new AddItemRequest
            {
                UserId = user1,
                Item = new CartItem
                {
                    ProductId = "product-1",
                    Quantity = 2
                }
            });

            await client.AddItemAsync(new AddItemRequest
            {
                UserId = user1,
                Item = new CartItem
                {
                    ProductId = "product-2",
                    Quantity = 3
                }
            });

            await client.AddItemAsync(new AddItemRequest
            {
                UserId = user2,
                Item = new CartItem
                {
                    ProductId = "product-1",
                    Quantity = 1
                }
            });

            var cart1 = await client.GetCartAsync(
                new GetCartRequest { UserId = user1 });

            var cart2 = await client.GetCartAsync(
                new GetCartRequest { UserId = user2 });

            Assert.Equal(2, cart1.Items.Count);
            Assert.Equal(2, cart1.Items[0].Quantity);
            Assert.Equal(3, cart1.Items[1].Quantity);

            Assert.Single(cart2.Items);
            Assert.Equal(1, cart2.Items[0].Quantity);

            await client.EmptyCartAsync(
                new EmptyCartRequest { UserId = user1 });

            await client.EmptyCartAsync(
                new EmptyCartRequest { UserId = user2 });

            channel.Dispose();
        }

        [Fact]
        public async Task EmptyCart_OnlyClearsRequestedUser()
        {
            using var server = await _host.StartAsync();
            var httpClient = server.GetTestClient();

            var channel = GrpcChannel.ForAddress(
                httpClient.BaseAddress,
                new GrpcChannelOptions { HttpClient = httpClient });

            var client = new CartServiceClient(channel);

            string user1 = Guid.NewGuid().ToString();
            string user2 = Guid.NewGuid().ToString();

            await client.AddItemAsync(new AddItemRequest
            {
                UserId = user1,
                Item = new CartItem
                {
                    ProductId = "product-1",
                    Quantity = 2
                }
            });

            await client.AddItemAsync(new AddItemRequest
            {
                UserId = user2,
                Item = new CartItem
                {
                    ProductId = "product-2",
                    Quantity = 4
                }
            });

            await client.EmptyCartAsync(
                new EmptyCartRequest { UserId = user1 });

            var cart1 = await client.GetCartAsync(
                new GetCartRequest { UserId = user1 });

            var cart2 = await client.GetCartAsync(
                new GetCartRequest { UserId = user2 });

            Assert.Empty(cart1.Items);
            Assert.Single(cart2.Items);
            Assert.Equal("product-2", cart2.Items[0].ProductId);
            Assert.Equal(4, cart2.Items[0].Quantity);

            await client.EmptyCartAsync(
                new EmptyCartRequest { UserId = user2 });

            channel.Dispose();
        }
    }
}
