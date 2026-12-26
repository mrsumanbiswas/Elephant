import 'package:flutter/material.dart';
import 'package:mobile/themes/app_themes.dart';
import 'package:qr_flutter/qr_flutter.dart';

/// A QR code with dark modules on a white card in every theme, which is what
/// scanners expect.
class QrCard extends StatelessWidget {
  final String data;
  final double size;
  final double radius;
  final double padding;

  const QrCard({
    super.key,
    required this.data,
    required this.size,
    this.radius = Radii.lg,
    this.padding = Insets.lg,
  });

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: EdgeInsets.all(padding),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(radius),
        border: Border.all(color: context.tokens.hairline),
      ),
      child: QrImageView(
        data: data,
        size: size,
        padding: const EdgeInsets.all(10),
        eyeStyle: const QrEyeStyle(
          eyeShape: QrEyeShape.circle,
          color: Colors.black,
        ),
        dataModuleStyle: const QrDataModuleStyle(
          dataModuleShape: QrDataModuleShape.circle,
          color: Colors.black,
        ),
      ),
    );
  }
}
