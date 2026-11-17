
jest.mock('simple-card-validator');
jest.mock('uuid', () => ({
  v4: jest.fn()
}));

const charge = require('../charge');
const cardValidator = require('simple-card-validator');
const { v4: uuidv4 } = require('uuid');

describe('Payment Service - Charge Unit Tests', () => {
  beforeEach(() => {
    jest.clearAllMocks();
    uuidv4.mockReturnValue('test-transaction-id');
  });

  test('should process a valid VISA card', () => {
    cardValidator.mockReturnValue({
      getCardDetails: () => ({
        card_type: 'visa',
        valid: true
      })
    });

    const request = {
      amount: { currency_code: 'USD', units: 10, nanos: 0 },
      credit_card: {
        credit_card_number: '4111111111111111',
        credit_card_expiration_month: 12,
        credit_card_expiration_year: 2030
      }
    };

    const result = charge(request);

    expect(result.transaction_id).toBe('test-transaction-id');
    expect(uuidv4).toHaveBeenCalledTimes(1);
  });

  test('should process a valid Mastercard', () => {
    cardValidator.mockReturnValue({
      getCardDetails: () => ({
        card_type: 'mastercard',
        valid: true
      })
    });

    const request = {
      amount: { currency_code: 'USD', units: 20, nanos: 0 },
      credit_card: {
        credit_card_number: '5555555555554444',
        credit_card_expiration_month: 12,
        credit_card_expiration_year: 2030
      }
    };

    const result = charge(request);

    expect(result.transaction_id).toBe('test-transaction-id');
  });

  test('should reject an invalid credit card', () => {
    cardValidator.mockReturnValue({
      getCardDetails: () => ({
        card_type: 'visa',
        valid: false
      })
    });

    const request = {
      amount: { currency_code: 'USD', units: 10, nanos: 0 },
      credit_card: {
        credit_card_number: 'invalid-card',
        credit_card_expiration_month: 12,
        credit_card_expiration_year: 2030
      }
    };

    expect(() => charge(request)).toThrow('Credit card info is invalid');
  });

  test('should reject an unsupported card type', () => {
    cardValidator.mockReturnValue({
      getCardDetails: () => ({
        card_type: 'amex',
        valid: true
      })
    });

    const request = {
      amount: { currency_code: 'USD', units: 10, nanos: 0 },
      credit_card: {
        credit_card_number: '378282246310005',
        credit_card_expiration_month: 12,
        credit_card_expiration_year: 2030
      }
    };

    expect(() => charge(request)).toThrow(
      'Sorry, we cannot process amex credit cards. Only VISA or MasterCard is accepted.'
    );
  });

  test('should reject an expired credit card', () => {
    cardValidator.mockReturnValue({
      getCardDetails: () => ({
        card_type: 'visa',
        valid: true
      })
    });

    const request = {
      amount: { currency_code: 'USD', units: 10, nanos: 0 },
      credit_card: {
        credit_card_number: '4111111111111111',
        credit_card_expiration_month: 1,
        credit_card_expiration_year: 2020
      }
    };

    expect(() => charge(request)).toThrow('expired on 1/2020');
  });
});
