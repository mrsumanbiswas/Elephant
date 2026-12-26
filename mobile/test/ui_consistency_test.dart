import 'dart:math' as math;
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/intl.dart' show DateFormat;
import 'package:mobile/core/qr_codes.dart';
import 'package:mobile/l10n/app_localizations.dart';
import 'package:mobile/pages/settings/proxy_section.dart';
import 'package:mobile/services/proxy_settings.dart';
import 'package:mobile/themes/app_themes.dart';
import 'package:mobile/widgets/chat_page_widgets.dart';
import 'package:mobile/widgets/date_locale.dart';
import 'package:mobile/widgets/ui/feedback.dart';
import 'package:mobile/widgets/ui/qr_card.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'chat_harness.dart';

Widget _app(
  Widget child, {
  ThemeType theme = ThemeType.frost,
  Locale? locale,
}) => MaterialApp(
  theme: AppThemes.getTheme(theme),
  locale: locale,
  localizationsDelegates: AppLocalizations.localizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  builder: (context, child) => DateLocale(child: child!),
  home: Scaffold(body: child),
);

/// A button that runs [open] with a context below the app.
Widget _opener(void Function(BuildContext context) open) => Builder(
  builder: (context) =>
      TextButton(onPressed: () => open(context), child: const Text('Open')),
);

double _contrast(Color a, Color b) {
  final x = a.computeLuminance(), y = b.computeLuminance();
  return (math.max(x, y) + 0.05) / (math.min(x, y) + 0.05);
}

void main() {
  setUpAll(mockPlatformChannels);

  for (final theme in ThemeType.values) {
    testWidgets('the scanner reads a QR card: ${theme.name}', (tester) async {
      const link = 'https://elephant.commandlinecoding.in/u/maya.2723';
      final boundary = GlobalKey();
      await tester.pumpWidget(
        _app(
          Center(
            child: RepaintBoundary(
              key: boundary,
              child: const QrCard(data: link, size: 200),
            ),
          ),
          theme: theme,
        ),
      );

      final text = await tester.runAsync(() async {
        final render =
            boundary.currentContext!.findRenderObject()!
                as RenderRepaintBoundary;
        final image = await render.toImage(pixelRatio: 2);
        final rgba = (await image.toByteData(
          format: ui.ImageByteFormat.rawRgba,
        ))!.buffer.asUint8List();
        final brightness = Uint8List(image.width * image.height);
        for (var i = 0; i < brightness.length; i++) {
          brightness[i] =
              (rgba[i * 4] + rgba[i * 4 + 1] + rgba[i * 4 + 2]) ~/ 3;
        }
        return decodeQr(
          brightness,
          width: image.width,
          height: image.height,
          rowStride: image.width,
        );
      });
      expect(text, link);
    });

    testWidgets('the error icon stands out: ${theme.name}', (tester) async {
      await tester.pumpWidget(
        _app(
          _opener((c) => showSnack(c, 'Failed', isError: true)),
          theme: theme,
        ),
      );
      await tester.tap(find.text('Open'));
      await tester.pumpAndSettle();
      final icon = tester.widget<Icon>(
        find.byIcon(Icons.error_outline_rounded),
      );
      final bar = AppThemes.getTheme(theme).snackBarTheme.backgroundColor!;
      expect(_contrast(icon.color!, bar), greaterThanOrEqualTo(3));
    });
  }

  testWidgets('the shared dialogs say Cancel in the app\'s language', (
    tester,
  ) async {
    late String cancel;
    await tester.pumpWidget(
      _app(
        _opener((c) {
          cancel = MaterialLocalizations.of(c).cancelButtonLabel;
          promptText(c, title: 'Name', initialValue: 'Ann');
        }),
        locale: const Locale('hi'),
      ),
    );
    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();
    expect(cancel, isNot('Cancel'));
    await tester.tap(find.text(cancel));
    // The field is still on screen while the dialog closes.
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  });

  testWidgets('the proxy address dialog closes cleanly', (tester) async {
    SharedPreferences.setMockInitialValues({});
    await ProxySettings.instance.set(enabled: true);
    addTearDown(() => ProxySettings.instance.set(enabled: false));
    await tester.pumpWidget(
      _app(const SingleChildScrollView(child: ProxySection())),
    );
    await tester.tap(find.text('Proxy address'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithText(FilledButton, 'Save'));
    await tester.pumpAndSettle();
    expect(find.byType(AlertDialog), findsNothing);
    expect(tester.takeException(), isNull);
  });

  for (final locale in AppLocalizations.supportedLocales) {
    testWidgets('dates are written in $locale', (tester) async {
      late String date;
      await tester.pumpWidget(
        _app(
          Builder(
            builder: (context) {
              date = DateFormat.yMMMMd().add_jm().format(
                DateTime(2026, 3, 9, 14, 5),
              );
              return Text(date);
            },
          ),
          locale: locale,
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(date.contains('March'), locale.languageCode == 'en');
    });
  }

  testWidgets('dates on screen follow a change of language', (tester) async {
    // Kept, so only the change of language can redraw it.
    final child = Builder(
      builder: (_) => Text(DateFormat.MMMM().format(DateTime(2026, 3))),
    );
    await tester.pumpWidget(_app(child, locale: const Locale('en')));
    await tester.pumpAndSettle();
    expect(find.text('March'), findsOne);

    await tester.pumpWidget(_app(child, locale: const Locale('hi')));
    await tester.pumpAndSettle();
    expect(find.text('March'), findsNothing);
  });

  for (final direction in TextDirection.values) {
    testWidgets('bubble tail and time follow ${direction.name}', (
      tester,
    ) async {
      final rtl = direction == TextDirection.rtl;
      await tester.pumpWidget(
        _app(
          Directionality(
            textDirection: direction,
            child: ChatBubble(
              message: testMessage('1', 'A long enough message', sender: 'me'),
              isMe: true,
            ),
          ),
        ),
      );
      expect(tester.takeException(), isNull);
      final box = tester.widget<AnimatedContainer>(
        find.byType(AnimatedContainer),
      );
      final radius = (box.decoration! as BoxDecoration).borderRadius!.resolve(
        direction,
      );
      final tail = rtl ? radius.bottomLeft : radius.bottomRight;
      final other = rtl ? radius.bottomRight : radius.bottomLeft;
      expect(tail.x, lessThan(other.x));
    });

    testWidgets('swipe to reply goes toward the middle: ${direction.name}', (
      tester,
    ) async {
      SharedPreferences.setMockInitialValues({});
      await showTestChat(
        tester,
        messages: [testMessage('1', 'Hello there')],
        wrap: (page) => Directionality(textDirection: direction, child: page),
      );
      final bubble = find.byType(ChatBubble);
      final start = tester.getTopLeft(bubble).dx;
      final inward = direction == TextDirection.rtl ? -1.0 : 1.0;
      final gesture = await tester.startGesture(
        tester.getCenter(
          find.textContaining('Hello there', findRichText: true),
        ),
      );
      await gesture.moveBy(Offset(30 * inward, 0));
      await gesture.moveBy(Offset(30 * inward, 0));
      await tester.pump();
      expect((tester.getTopLeft(bubble).dx - start) * inward, greaterThan(0));
      await gesture.cancel();
      await tester.pumpAndSettle();
    });
  }
}
