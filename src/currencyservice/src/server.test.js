// Disable Google Cloud Profiler during tests.
process.env.DISABLE_PROFILER = '1';
process.env.ENABLE_TRACING = '0';

const {
  _carry,
  getSupportedCurrencies,
  convert,
  check
} = require('../server');

describe('Currency Service Unit Tests', () => {

  // Test 1: Fractional carrying
  test('carry should correctly handle fractional amounts', () => {
    const amount = {
      units: 1.5,
      nanos: 750000000
    };

    const result = _carry(amount);

    expect(result.units).toBe(2);
    expect(result.nanos).toBe(250000000);
  });

  // Test 2: Supported currencies
  test('getSupportedCurrencies should return supported currency codes', () => {
    const callback = jest.fn();

    getSupportedCurrencies({}, callback);

    expect(callback).toHaveBeenCalledWith(
      null,
      expect.objectContaining({
        currency_codes: expect.arrayContaining([
          'EUR',
          'USD',
          'GBP',
          'JPY',
          'CAD'
        ])
      })
    );

    expect(callback.mock.calls[0][1].currency_codes).toHaveLength(33);
  });

// Test 3: Currency conversion
test('convert should correctly convert EUR to USD', () => {
  const call = {
    request: {
      from: {
        currency_code: 'EUR',
        units: 10,
        nanos: 0
      },
      to_code: 'USD'
    }
  };

  const callback = jest.fn();

  convert(call, callback);

  expect(callback).toHaveBeenCalledWith(
    null,
    expect.objectContaining({
      units: 11,
      currency_code: 'USD'
    })
  );

  const result = callback.mock.calls[0][1];

  expect(Math.abs(result.nanos - 305000000)).toBeLessThanOrEqual(1);
});

  // Test 4: Health check
  test('check should return SERVING status', () => {
    const callback = jest.fn();

    check({}, callback);

    expect(callback).toHaveBeenCalledWith(null, {
      status: 'SERVING'
    });
  });

});
