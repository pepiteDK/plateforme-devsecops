/*
 * Tests d'intégration du currencyservice.
 *
 * Le service est exposé par un vrai serveur gRPC, enregistré comme dans
 * main() (CurrencyService + Health, avec les vrais handlers de server.js et
 * le vrai fichier de taux data/currency_conversion.json), sur 127.0.0.1 et un
 * port libre. main() n'est pas appelée directement car elle écoute sur [::],
 * indisponible dans les conteneurs Docker sans IPv6. Les tests appellent
 * ensuite le service avec un vrai client gRPC généré à partir de
 * proto/demo.proto, comme le font le frontend et le checkoutservice.
 *
 * Exécution : npm run test:integration
 */

// Pas de profiler ni de traces pendant les tests.
process.env.DISABLE_PROFILER = '1';
process.env.ENABLE_TRACING = '0';

const path = require('path');
const grpc = require('@grpc/grpc-js');
const protoLoader = require('@grpc/proto-loader');

const PROTO_DIR = path.join(__dirname, '..', '..', 'proto');

function loadProto (file) {
  return grpc.loadPackageDefinition(protoLoader.loadSync(path.join(PROTO_DIR, file), {
    keepCase: true,
    longs: String,
    enums: String,
    defaults: true,
    oneofs: true
  }));
}

// Démarre le serveur sur un port libre et renvoie l'adresse obtenue.
function startServer (server) {
  return new Promise((resolve, reject) => {
    server.bindAsync('127.0.0.1:0', grpc.ServerCredentials.createInsecure(),
      (err, port) => (err ? reject(err) : resolve(`127.0.0.1:${port}`)));
  });
}

// Transforme un appel gRPC à callback en promesse.
function call (client, method, request) {
  return new Promise((resolve, reject) => {
    client[method](request, { deadline: Date.now() + 5000 }, (err, res) => (err ? reject(err) : resolve(res)));
  });
}

const { getSupportedCurrencies, convert, check } = require('../../server');

let server;
let currencyClient;
let healthClient;

beforeAll(async () => {
  const shop = loadProto('demo.proto').hipstershop;
  const health = loadProto('grpc/health/v1/health.proto').grpc.health.v1;

  // Même enregistrement que dans main().
  server = new grpc.Server();
  server.addService(shop.CurrencyService.service, { getSupportedCurrencies, convert });
  server.addService(health.Health.service, { check });
  const address = await startServer(server);

  currencyClient = new shop.CurrencyService(address, grpc.credentials.createInsecure());
  healthClient = new health.Health(address, grpc.credentials.createInsecure());

  await new Promise((resolve, reject) =>
    currencyClient.waitForReady(Date.now() + 5000, (err) => (err ? reject(err) : resolve())));
});

afterAll(async () => {
  if (currencyClient) currencyClient.close();
  if (healthClient) healthClient.close();
  if (server) await new Promise((resolve) => server.tryShutdown(resolve));
});

describe('Currency Service - tests d\'intégration gRPC', () => {
  test('GetSupportedCurrencies renvoie les 33 devises du fichier de taux', async () => {
    const res = await call(currencyClient, 'getSupportedCurrencies', {});

    expect(res.currency_codes).toHaveLength(33);
    expect(res.currency_codes).toEqual(expect.arrayContaining(['EUR', 'USD', 'GBP', 'JPY', 'CAD']));
  });

  test('Convert EUR -> USD applique le taux du fichier (1 EUR = 1.1305 USD)', async () => {
    const res = await call(currencyClient, 'convert', {
      from: { currency_code: 'EUR', units: 10, nanos: 0 },
      to_code: 'USD'
    });

    expect(res.currency_code).toBe('USD');
    expect(Number(res.units)).toBe(11);
    expect(Math.abs(res.nanos - 305000000)).toBeLessThanOrEqual(1);
  });

  test('Convert USD -> EUR puis EUR -> USD retrouve le montant de départ', async () => {
    const eur = await call(currencyClient, 'convert', {
      from: { currency_code: 'USD', units: 100, nanos: 0 },
      to_code: 'EUR'
    });
    const usd = await call(currencyClient, 'convert', {
      from: { currency_code: 'EUR', units: Number(eur.units), nanos: eur.nanos },
      to_code: 'USD'
    });

    expect(eur.currency_code).toBe('EUR');
    expect(Number(eur.units)).toBe(88);
    const backInUsd = Number(usd.units) + usd.nanos / 1e9;
    expect(Math.abs(backInUsd - 100)).toBeLessThan(0.01);
  });

  test('Convert vers la même devise ne change pas le montant', async () => {
    const res = await call(currencyClient, 'convert', {
      from: { currency_code: 'EUR', units: 42, nanos: 500000000 },
      to_code: 'EUR'
    });

    expect(res.currency_code).toBe('EUR');
    expect(Number(res.units)).toBe(42);
    expect(res.nanos).toBe(500000000);
  });

  test('Le health check gRPC répond SERVING', async () => {
    const res = await call(healthClient, 'check', { service: 'hipstershop.CurrencyService' });

    expect(res.status).toBe('SERVING');
  });
});
