import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mobile/services/api_services.dart';

DioException _error(int status, dynamic data) {
  final options = RequestOptions(path: '/messages/1');
  return DioException(
    requestOptions: options,
    type: DioExceptionType.badResponse,
    response: Response(requestOptions: options, statusCode: status, data: data),
  );
}

void main() {
  group('ApiService.errorMessage', () {
    test('prefers the server error field', () {
      final message = ApiService.errorMessage(
        _error(404, {'success': false, 'error': 'message not found'}),
      );
      expect(message, 'Message not found');
    });

    test('explains a missing route on an older server', () {
      final message = ApiService.errorMessage(
        _error(404, '404 page not found'),
        fallback: "Couldn't edit the message.",
      );
      expect(message, contains('may need updating'));
    });

    test('knows the JSON answer for a route the server lacks', () {
      for (final (status, text) in [
        (404, 'Route not found'),
        (405, 'Method not allowed'),
      ]) {
        final message = ApiService.errorMessage(
          _error(status, {'success': false, 'error': text}),
        );
        expect(message, contains('may need updating'));
      }
    });

    test('keeps what the server says when there are too many requests', () {
      expect(
        ApiService.errorMessage(_error(429, {'error': 'wait an hour'})),
        'Wait an hour',
      );
      expect(
        ApiService.errorMessage(_error(429, '')),
        'Too many requests. Please slow down.',
      );
    });

    test('falls back for other failures', () {
      final message = ApiService.errorMessage(
        _error(500, 'boom'),
        fallback: "Couldn't edit the message.",
      );
      expect(message, "Couldn't edit the message.");
    });
  });
}
