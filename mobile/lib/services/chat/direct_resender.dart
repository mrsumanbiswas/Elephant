import '../../models/message.dart';
import '../signal_service.dart';
import '../ws_service.dart';

/// Sends a direct message again when the server refused it because of the
/// devices it was encrypted for: they are out of date (`devices_changed`), or
/// only one was covered and there are several (`update_required`). The message
/// is encrypted again for the devices there are now, from the text this phone
/// kept, and sent with the same ID, so the server stores it once. A message
/// that can't be sent is handed to [hold], never thrown away.
class DirectResender {
  /// How many times one message is sent again before it is left. The server's
  /// answer is current, so one is enough, and this only stops a loop.
  static const int maxAttempts = 3;

  /// An old count is forgotten after this long, so a later change to the
  /// devices doesn't find it used up.
  static const Duration forgetAfter = Duration(minutes: 1);

  final String Function() myId;
  final Future<Message?> Function(String messageId) loadMessage;
  final Future<void> Function(Map<String, List<int>> devices, String myId)
  syncDevices;
  final Future<DirectPayload?> Function(
    String myId,
    String receiverId,
    String text,
  )
  prepare;
  final bool Function(Map<String, dynamic> frame) emit;

  /// Saves what couldn't be sent now, so it is sent when the socket is back.
  final Future<void> Function(String messageId, Map<String, dynamic> payload)
  requeue;
  final DateTime Function() now;

  /// Asks the server which devices the receiver and we have now.
  final Future<void> Function(String receiverId, String myId)? refreshDevices;

  /// Keeps a message that couldn't be sent, to try again later.
  final Future<void> Function(Message message)? hold;

  final Map<String, (int, DateTime)> _attempts = {};

  DirectResender({
    required this.myId,
    required this.loadMessage,
    required this.syncDevices,
    required this.prepare,
    required this.emit,
    required this.requeue,
    this.refreshDevices,
    this.hold,
    this.now = DateTime.now,
  });

  /// Sends [messageId] again for the devices in [devices] (user ID to device
  /// numbers, as the server sent them). False if it wasn't: it is gone,
  /// deleted or ran out, or it can't be sent now and was held.
  Future<bool> resend(String messageId, Map<String, List<int>> devices) =>
      _refused(messageId, (me, _) => syncDevices(devices, me));

  /// The server said the message didn't cover every device (it carried no
  /// copies and there are several): learns the devices, then sends it again.
  Future<bool> resendRefused(String messageId, String receiverId) async {
    final sent = await _refused(
      messageId,
      (me, _) async => refreshDevices?.call(receiverId, me),
    );
    // Without a message to send, the next one still needs the right list.
    if (!sent && await loadMessage(messageId) == null) {
      await refreshDevices?.call(receiverId, myId());
    }
    return sent;
  }

  /// The server couldn't take the message: keep it for later.
  Future<void> failed(String messageId) async {
    final message = await loadMessage(messageId);
    if (message != null && !message.isDeleted && !_ranOut(message, now())) {
      await hold?.call(message);
    }
  }

  /// Tries a held message again. True when there is nothing left to do with
  /// it: it was sent, or it is gone or ran out.
  Future<bool> retry(String messageId) async {
    final message = await loadMessage(messageId);
    if (message == null || message.isDeleted || message.receiverId.isEmpty) {
      return true;
    }
    if (_ranOut(message, now())) return true;
    final me = myId();
    await refreshDevices?.call(message.receiverId, me);
    final frame = await _encrypt(message, me);
    return frame != null && emit(frame.$1);
  }

  static bool _ranOut(Message message, DateTime at) =>
      message.expiresAt != null && !message.expiresAt!.isAfter(at);

  Future<bool> _refused(
    String messageId,
    Future<void> Function(String me, Message message) learnDevices,
  ) async {
    final message = await loadMessage(messageId);
    if (message == null || message.isDeleted || message.receiverId.isEmpty) {
      return false;
    }
    final at = now();
    if (_ranOut(message, at)) return false;

    final seen = _attempts[messageId];
    final count = seen != null && at.difference(seen.$2) < forgetAfter
        ? seen.$1 + 1
        : 1;
    if (count > maxAttempts) {
      await hold?.call(message);
      return false;
    }
    _attempts[messageId] = (count, at);

    (Map<String, dynamic>, Map<String, dynamic>)? built;
    try {
      final me = myId();
      await learnDevices(me, message);
      built = await _encrypt(message, me);
    } catch (e) {
      await hold?.call(message);
      rethrow;
    }
    if (built == null) {
      await hold?.call(message);
      return false;
    }
    if (!emit(built.$1)) await requeue(messageId, built.$2);
    return true;
  }

  /// The frame for [message] and what to queue if it can't go now.
  Future<(Map<String, dynamic>, Map<String, dynamic>)?> _encrypt(
    Message message,
    String me,
  ) async {
    final payload = await prepare(me, message.receiverId, message.content);
    if (payload == null) return null;
    final life = message.expiresAt?.difference(now());
    final silent = message.isAction || message.silent;
    final frame = WebSocketService.chatFrame(
      messageId: message.id,
      receiverId: message.receiverId,
      content: payload.content,
      copies: payload.copies,
      replyToMessageId: message.replyToMessageId,
      silent: silent,
      expiresIn: life,
    );
    return (
      frame,
      {
        'messageId': message.id,
        'receiverId': message.receiverId,
        'groupId': null,
        'content': payload.content,
        'copies': payload.copies,
        'replyToMessageId': message.replyToMessageId,
        'silent': silent,
        'expiresIn': life?.inSeconds,
      },
    );
  }
}
