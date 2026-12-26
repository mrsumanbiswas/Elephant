import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

/// Makes [DateFormat] write dates and times in the app's language.
///
/// The date symbols are loaded by Flutter's own localisation delegates, which
/// cover every language the app offers.
class DateLocale extends StatefulWidget {
  final Widget child;

  const DateLocale({super.key, required this.child});

  @override
  State<DateLocale> createState() => _DateLocaleState();
}

class _DateLocaleState extends State<DateLocale> {
  Locale? _locale;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final locale = Localizations.localeOf(context);
    if (locale == _locale) return;
    final changed = _locale != null;
    _locale = locale;
    final name = Intl.canonicalizedLocale(locale.toString());
    Intl.defaultLocale = DateFormat.localeExists(name) ? name : 'en_US';
    // Dates already on screen don't listen for the language, so redraw them.
    if (!changed) return;
    // Children can't be walked while they are being built.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) context.visitChildElements(_rebuild);
    });
  }

  static void _rebuild(Element element) {
    element
      ..markNeedsBuild()
      ..visitChildren(_rebuild);
  }

  @override
  Widget build(BuildContext context) => widget.child;
}
