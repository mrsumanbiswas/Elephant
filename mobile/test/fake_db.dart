import 'package:sqflite_sqlcipher/sqflite.dart';

/// A database in memory that understands the simple conditions the app uses:
/// `=`, `LIKE`, `NOT LIKE` and `IS NULL`, joined with `AND`.
class FakeDb implements Database {
  final Map<String, List<Map<String, Object?>>> tables = {};

  /// Told about every query, before it is answered.
  void Function(String table, String? where)? onQuery;

  List<Map<String, Object?>> rows(String table) =>
      tables.putIfAbsent(table, () => []);

  static bool _like(Object? value, Object? pattern) => RegExp(
    '^${'$pattern'.split('%').map(RegExp.escape).join('.*')}\$',
    dotAll: true,
  ).hasMatch('$value');

  bool Function(Map<String, Object?>) _test(
    String? where,
    List<Object?>? args,
  ) {
    if (where == null) return (_) => true;
    var next = 0;
    final checks = <bool Function(Map<String, Object?>)>[];
    for (final part in where.split(' AND ')) {
      final words = part.replaceAll(' COLLATE NOCASE', '').trim().split(' ');
      final column = words.first;
      final rest = words.skip(1).join(' ');
      if (rest == 'IS NULL') {
        checks.add((r) => r[column] == null);
        continue;
      }
      final arg = args![next++];
      checks.add(switch (rest) {
        '= ?' => (r) => '${r[column]}'.toLowerCase() == '$arg'.toLowerCase(),
        'LIKE ?' => (r) => _like(r[column], arg),
        'NOT LIKE ?' => (r) => !_like(r[column], arg),
        _ => throw UnsupportedError(part),
      });
    }
    return (row) => checks.every((c) => c(row));
  }

  @override
  Future<List<Map<String, Object?>>> query(
    String table, {
    bool? distinct,
    List<String>? columns,
    String? where,
    List<Object?>? whereArgs,
    String? groupBy,
    String? having,
    String? orderBy,
    int? limit,
    int? offset,
  }) async {
    onQuery?.call(table, where);
    final found = rows(table).where(_test(where, whereArgs)).toList();
    if (orderBy != null) {
      final words = orderBy.split(' ');
      found.sort(
        (a, b) => (a[words.first] as int).compareTo(b[words.first] as int),
      );
      if (words.last == 'DESC') found.setAll(0, found.reversed.toList());
    }
    return [for (final r in found.take(limit ?? found.length)) Map.of(r)];
  }

  @override
  Future<int> insert(
    String table,
    Map<String, Object?> values, {
    String? nullColumnHack,
    ConflictAlgorithm? conflictAlgorithm,
  }) async {
    final list = rows(table);
    if (values['id'] != null) {
      final at = list.indexWhere((r) => r['id'] == values['id']);
      if (at >= 0) {
        if (conflictAlgorithm != ConflictAlgorithm.ignore) {
          list[at] = Map.of(values);
        }
        return 0;
      }
    }
    list.add(Map.of(values));
    return 1;
  }

  @override
  Future<int> update(
    String table,
    Map<String, Object?> values, {
    String? where,
    List<Object?>? whereArgs,
    ConflictAlgorithm? conflictAlgorithm,
  }) async {
    final found = rows(table).where(_test(where, whereArgs)).toList();
    for (final r in found) {
      r.addAll(values);
    }
    return found.length;
  }

  @override
  Future<int> delete(
    String table, {
    String? where,
    List<Object?>? whereArgs,
  }) async {
    final before = rows(table).length;
    rows(table).removeWhere(_test(where, whereArgs));
    return before - rows(table).length;
  }

  @override
  Batch batch() => _FakeBatch(this);

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _FakeBatch implements Batch {
  _FakeBatch(this.db);
  final FakeDb db;
  final List<Future<void> Function()> steps = [];

  @override
  void insert(
    String table,
    Map<String, Object?> values, {
    String? nullColumnHack,
    ConflictAlgorithm? conflictAlgorithm,
  }) => steps.add(
    () => db.insert(table, values, conflictAlgorithm: conflictAlgorithm),
  );

  @override
  Future<List<Object?>> commit({
    bool? exclusive,
    bool? noResult,
    bool? continueOnError,
  }) async {
    for (final step in steps) {
      await step();
    }
    return const [];
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}
