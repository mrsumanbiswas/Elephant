import 'package:flutter/foundation.dart';

import '../core/message_envelope.dart';
import '../models/group.dart';
import '../models/message.dart';
import 'api_services.dart';

/// Who may post in a group: whether only admins do, and who they are (lower-case
/// user IDs).
typedef PostingRights = ({bool adminsOnly, Set<String> admins});

/// The rule of an admins-only group, checked on what arrives. The server can't
/// read an encrypted group's messages, so it lets a member's silent frame
/// through, and every app drops one that isn't an action
/// (docs/GROUP_E2EE.md).
class AdminsOnlyRule {
  AdminsOnlyRule({Future<PostingRights> Function(String groupId)? load})
    : _load = load ?? _fromServer;

  /// The one the app uses. Tests replace it.
  static AdminsOnlyRule instance = AdminsOnlyRule();

  final Future<PostingRights> Function(String groupId) _load;
  final Map<String, ({DateTime at, PostingRights rights})> _cache = {};

  static const Duration _life = Duration(seconds: 20);

  static Future<PostingRights> _fromServer(String groupId) async {
    final api = ApiService();
    final group = Group.fromJson(
      ApiService.dataMap((await api.getGroup(groupId)).data),
    );
    final members = ApiService.dataList(
      (await api.getGroupMembers(groupId)).data,
    ).map((m) => GroupMember.fromJson(Map<String, dynamic>.from(m)));
    return (
      adminsOnly: group.adminsOnly,
      admins: {
        for (final m in members)
          if (m.isAdmin) m.userId.toLowerCase(),
      },
    );
  }

  /// The group's rights, or null if they can't be learned now.
  Future<PostingRights?> rightsIn(String groupId) async {
    final cached = _cache[groupId.toLowerCase()];
    if (cached != null && DateTime.now().difference(cached.at) < _life) {
      return cached.rights;
    }
    try {
      final rights = await _load(groupId);
      _cache[groupId.toLowerCase()] = (at: DateTime.now(), rights: rights);
      return rights;
    } catch (e) {
      debugPrint("Couldn't check who may post in $groupId: $e");
      return null;
    }
  }

  /// Whether to take [message] (already decrypted) in a group. Only a silent
  /// one that isn't an action needs checking: the server refuses the rest.
  Future<bool> allows(String groupId, Message message) async {
    if (!message.silent ||
        message.isAction ||
        MessageEnvelope.isUnreadable(message.content) ||
        message.senderId == 'me') {
      return true;
    }
    final rights = await rightsIn(groupId);
    if (rights == null) return false;
    return !rights.adminsOnly ||
        rights.admins.contains(message.senderId.trim().toLowerCase());
  }
}
