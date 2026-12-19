/*
 * Tests d'intégration du paymentservice.
 *
 * Le service est construit avec la vraie classe HipsterShopServer (vrais
 * protos, vrais handlers, vraie validation de carte dans charge.js, sans
 * aucun mock), puis exposé sur 127.0.0.1 et un port libre. listen() n'est pas
 * appelée directement car elle écoute sur [::], indisponible dans les
 * conteneurs Docker sans IPv6. Les tests appellent ensuite le service avec un
 * vrai client gRPC, comme le fait le checkoutservice.
 *
 * Exécution : npm run test:integration
 */

// Pas de profiler ni de traces pendant les tests.
process.env.DISABLE_PROFILER = '1';
process.env.ENABLE_TRACING = '0';

const path = require('path');
const grpc = require('@grpc/grpc-js');
const HipsterShopServer = require('../../server');

const PROTO_ROOT = path.join(__dirname, '..', '..', 'proto');
const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const NEXT_YEAR = new Date().getFullYear() + 1;

let shopServer;
let paymentClient;
let healthClient;

function call (client, method, request) {
  return new Promise((resolve, reject) => {
    client[method](request, { deadline: Date.now() + 5000 }, (err, res) => (err ? reject(err) : resolve(res)));
  });
}

function chargeRequest (cardNumber, month = 1, year = NEXT_YEAR) {
  return {
    amount: { currency_code: 'EUR', units: 29, nanos: 990000000 },
    credit_card: {
      credit_card_number: cardNumber,
      credit_card_cvv: 672,
      credit_card_expiration_month: month,
      credit_card_expiration_year: year
    }
  };
}

beforeAll(async () => {
  shopServer = new HipsterShopServer(PROTO_ROOT);

  const port = await new Promise((resolve, reject) => {
    shopServer.server.bindAsync('127.0.0.1:0', grpc.ServerCredentials.createInsecure(),
      (err, p) => (err ? reject(err) : resolve(p)));
  });
  const address = `127.0.0.1:${port}`;

  // Clients générés à partir des mêmes protos que le serveur.
  const shop = shopServer.packages.hipsterShop.hipstershop;
  const health = shopServer.packages.health.grpc.health.v1;
  paymentClient = new shop.PaymentService(address, grpc.credentials.createInsecure());
  healthClient = new health.Health(address, grpc.credentials.createInsecure());

  await new Promise((resolve, reject) =>
    paymentClient.waitForReady(Date.now() + 5000, (err) => (err ? reject(err) : resolve())));
});

afterAll(async () => {
  if (paymentClient) paymentClient.close();
  if (healthClient) healthClient.close();
  if (shopServer) await new Promise((resolve) => shopServer.server.tryShutdown(resolve));
});

describe('Payment Service - tests d\'intégration gRPC', () => {
  test('Charge accepte une carte VISA valide et renvoie un identifiant de transaction', async () => {
    const res = await call(paymentClient, 'charge', chargeRequest('4432801561520454'));

    expect(res.transaction_id).toMatch(UUID_PATTERN);
  });

  test('Charge accepte une carte MasterCard valide', async () => {
    const res = await call(paymentClient, 'charge', chargeRequest('5555555555554444'));

    expect(res.transaction_id).toMatch(UUID_PATTERN);
  });

  test('Deux paiements reçoivent des identifiants de transaction différents', async () => {
    const first = await call(paymentClient, 'charge', chargeRequest('4432801561520454'));
    const second = await call(paymentClient, 'charge', chargeRequest('4432801561520454'));

    expect(first.transaction_id).not.toBe(second.transaction_id);
  });

  test('Charge refuse un numéro de carte invalide', async () => {
    await expect(call(paymentClient, 'charge', chargeRequest('1234567890123456')))
      .rejects.toThrow(/invalid/i);
  });

  test('Charge refuse une carte American Express', async () => {
    await expect(call(paymentClient, 'charge', chargeRequest('378282246310005')))
      .rejects.toThrow(/Only VISA or MasterCard/);
  });

  test('Charge refuse une carte expirée', async () => {
    await expect(call(paymentClient, 'charge', chargeRequest('4432801561520454', 1, 2000)))
      .rejects.toThrow(/expired/);
  });

  test('Le health check gRPC répond SERVING', async () => {
    const res = await call(healthClient, 'check', { service: 'hipstershop.PaymentService' });

    expect(res.status).toBe('SERVING');
  });
});
