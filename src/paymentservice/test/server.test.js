
jest.mock('../charge', () => jest.fn());

const HipsterShopServer = require('../server');
const charge = require('../charge');

describe('Payment Service - gRPC Handlers', () => {
  beforeEach(() => {
    jest.clearAllMocks();
  });

  describe('ChargeServiceHandler', () => {
    test('should return a transaction when payment succeeds', () => {
      const request = {
        amount: { currency_code: 'USD', units: 10, nanos: 0 },
        credit_card: {
          credit_card_number: '4111111111111111',
          credit_card_expiration_month: 12,
          credit_card_expiration_year: 2030
        }
      };

      const expectedResponse = {
        transaction_id: 'test-transaction-id'
      };

      charge.mockReturnValue(expectedResponse);

      const callback = jest.fn();

      HipsterShopServer.ChargeServiceHandler(
        { request },
        callback
      );

      expect(charge).toHaveBeenCalledWith(request);
      expect(callback).toHaveBeenCalledWith(null, expectedResponse);
    });

    test('should return an error when payment fails', () => {
      const error = new Error('Payment failed');

      charge.mockImplementation(() => {
        throw error;
      });

      const callback = jest.fn();

      HipsterShopServer.ChargeServiceHandler(
        { request: {} },
        callback
      );

      expect(callback).toHaveBeenCalledWith(error);
    });
  });

  describe('CheckHandler', () => {
    test('should return SERVING status', () => {
      const callback = jest.fn();

      HipsterShopServer.CheckHandler({}, callback);

      expect(callback).toHaveBeenCalledWith(null, {
        status: 'SERVING'
      });
    });
  });
});
