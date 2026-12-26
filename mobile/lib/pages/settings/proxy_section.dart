import 'package:flutter/material.dart';
import 'package:mobile/services/proxy_settings.dart';
import 'package:mobile/widgets/ui/components.dart';

/// Shows whether traffic goes through the proxy.
class ProxyStatusChip extends StatelessWidget {
  final ProxySettings settings;
  const ProxyStatusChip({super.key, required this.settings});

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final (icon, color) = switch (settings.status) {
      ProxyStatus.off => (Icons.public_rounded, scheme.outline),
      ProxyStatus.waiting => (Icons.shield_outlined, scheme.primary),
      ProxyStatus.working => (Icons.shield_rounded, scheme.primary),
      ProxyStatus.failed => (Icons.error_outline_rounded, scheme.error),
    };
    return Chip(
      avatar: Icon(icon, size: 16, color: color),
      label: Text(settings.chipLabel),
      visualDensity: VisualDensity.compact,
    );
  }
}

/// The "Network" part of Privacy & security: send traffic through a SOCKS
/// proxy such as Orbot.
class ProxySection extends StatelessWidget {
  const ProxySection({super.key});

  @override
  Widget build(BuildContext context) {
    final s = ProxySettings.instance;
    return ListenableBuilder(
      listenable: s,
      builder: (context, _) => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const SectionLabel('Network'),
          Section(
            children: [
              ElephantTile(
                icon: Icons.shield_outlined,
                title: 'Connect through a proxy',
                subtitle: s.enabled
                    ? 'Messages, sign-in, link previews and push registration '
                          'go through the SOCKS proxy. If it can\'t be '
                          'reached, nothing is sent directly instead.'
                    : 'Send traffic through a SOCKS proxy such as Orbot (Tor).',
                showChevron: false,
                trailing: Switch(
                  value: s.enabled,
                  onChanged: (on) => s.set(enabled: on),
                ),
              ),
              if (s.enabled) ...[
                ElephantTile(
                  icon: Icons.dns_outlined,
                  title: 'Proxy address',
                  subtitle: '${s.host}:${s.port}',
                  onTap: () => showDialog<void>(
                    context: context,
                    builder: (_) => const _ProxyAddressDialog(),
                  ),
                ),
                ElephantTile(
                  icon: Icons.info_outline_rounded,
                  title: 'Status',
                  subtitle: s.status == ProxyStatus.failed
                      ? (s.error ?? 'The proxy could not be reached.')
                      : 'Calls don\'t go through the proxy. They use your '
                            'server\'s relay if it has one, which hides your '
                            'address from the other person, and otherwise '
                            'connect directly. Push notifications arrive '
                            'through your push app.',
                  showChevron: false,
                  trailing: ProxyStatusChip(settings: s),
                ),
              ],
            ],
          ),
        ],
      ),
    );
  }
}

class _ProxyAddressDialog extends StatefulWidget {
  const _ProxyAddressDialog();

  @override
  State<_ProxyAddressDialog> createState() => _ProxyAddressDialogState();
}

class _ProxyAddressDialogState extends State<_ProxyAddressDialog> {
  late final _host = TextEditingController(text: ProxySettings.instance.host);
  late final _port = TextEditingController(
    text: '${ProxySettings.instance.port}',
  );
  String? _error;

  @override
  void dispose() {
    _host.dispose();
    _port.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final settings = ProxySettings.instance;
    try {
      await settings.set(
        enabled: settings.enabled,
        host: _host.text,
        port: int.tryParse(_port.text.trim()) ?? -1,
      );
      if (mounted) Navigator.pop(context);
    } on ArgumentError catch (e) {
      if (mounted) setState(() => _error = '${e.message}');
    }
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: const Text('Proxy address'),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          TextField(
            controller: _host,
            decoration: const InputDecoration(labelText: 'Address'),
          ),
          TextField(
            controller: _port,
            keyboardType: TextInputType.number,
            decoration: InputDecoration(labelText: 'Port', errorText: _error),
          ),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: const Text('Cancel'),
        ),
        FilledButton(
          style: FilledButton.styleFrom(minimumSize: const Size(88, 44)),
          onPressed: _save,
          child: const Text('Save'),
        ),
      ],
    );
  }
}
