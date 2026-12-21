@Plugin()
library;

import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:denial_sdk/composition.dart';
import 'package:denial_sdk/system.dart';
import 'package:denial_flutter_sdk/actions.dart';
import 'package:denial_flutter_sdk/dashboard.dart';
import 'package:denial_flutter_sdk/launcher.dart';
import 'package:denial_flutter_sdk/lock_screen.dart';
import 'package:denial_flutter_sdk/services.dart';
import 'package:denial_flutter_sdk/status_bar.dart';
import 'package:denial_flutter_sdk/surfaces.dart';
import 'package:denial_flutter_sdk/window_rules.dart';
import 'package:material_ui/material_ui.dart' show Icons, IconButton, LinearProgressIndicator, Theme;
import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// Kikite's MPRIS bus name, exported by `lib/core/desktop/mpris_service.dart`.
const String _kikiteService = 'org.mpris.MediaPlayer2.kikite';

/// Kikite's Wayland app id, from `linux/packaging/kikite.desktop`.
const String _kikiteAppId = 'com.pulsar.kikite';

/// A now-playing card driven by Kikite's MPRIS state. Shared by the desktop
/// surface, dashboard card and lock widget so they stay consistent.
class KikiteNowPlaying extends ConsumerWidget {
  const KikiteNowPlaying({super.key, this.compact = false});

  final bool compact;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final media = ShellServicesScope.of(context).media;
    return ref.watch(media).when(
      loading: () => const SizedBox.shrink(),
      error: (_, _) => const SizedBox.shrink(),
      data: (state) {
        if (!state.available || state.serviceName != _kikiteService) {
          return const SizedBox.shrink();
        }
        return _NowPlayingBody(state: state, compact: compact);
      },
    );
  }
}

class _NowPlayingBody extends StatefulWidget {
  const _NowPlayingBody({required this.state, required this.compact});

  final MprisPlaybackState state;
  final bool compact;

  @override
  State<_NowPlayingBody> createState() => _NowPlayingBodyState();
}

class _NowPlayingBodyState extends State<_NowPlayingBody> {
  Timer? _ticker;
  Duration _position = Duration.zero;

  @override
  void initState() {
    super.initState();
    _position = widget.state.positionAt(DateTime.now());
    if (widget.state.playing) _startTicker();
  }

  @override
  void didUpdateWidget(covariant _NowPlayingBody old) {
    super.didUpdateWidget(old);
    if (old.state != widget.state) {
      _position = widget.state.positionAt(DateTime.now());
      if (widget.state.playing) {
        _startTicker();
      } else {
        _ticker?.cancel();
        _ticker = null;
      }
    }
  }

  void _startTicker() {
    _ticker ??= Timer.periodic(const Duration(seconds: 1), (_) {
      if (!mounted) return;
      setState(() => _position = widget.state.positionAt(DateTime.now()));
    });
  }

  @override
  void dispose() {
    _ticker?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final state = widget.state;
    final title = state.title.isEmpty ? 'Unknown track' : state.title;
    final artist = state.artistLabel;
    final progress = state.length > Duration.zero
        ? (_position.inMilliseconds / state.length.inMilliseconds).clamp(0.0, 1.0)
        : 0.0;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title, maxLines: 1, overflow: TextOverflow.ellipsis),
        if (artist.isNotEmpty && !widget.compact)
          Text(artist, maxLines: 1, overflow: TextOverflow.ellipsis),
        if (state.length > Duration.zero)
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: LinearProgressIndicator(value: progress, minHeight: 3),
          ),
        if (!widget.compact) ...[
          const SizedBox(height: 8),
          Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              IconButton(
                icon: const Icon(Icons.skip_previous),
                iconSize: 20,
                onPressed: () => unawaited(_send('previous')),
                tooltip: 'Previous',
              ),
              IconButton(
                icon: Icon(state.playing ? Icons.pause : Icons.play_arrow),
                iconSize: 24,
                onPressed: () => unawaited(_send('togglePlayPause')),
                tooltip: state.playing ? 'Pause' : 'Play',
              ),
              IconButton(
                icon: const Icon(Icons.skip_next),
                iconSize: 20,
                onPressed: () => unawaited(_send('next')),
                tooltip: 'Next',
              ),
            ],
          ),
        ],
      ],
    );
  }

  Future<void> _send(String action) async {
    try {
      final client = HttpClient()..connectionTimeout = const Duration(seconds: 2);
      final request = await client.postUrl(
        Uri.parse('${_kikiteIpcBaseUrl()}/control'),
      );
      request.headers.set(HttpHeaders.contentTypeHeader, 'application/json');
      request.write(jsonEncode({'action': action}));
      final response = await request.close();
      await response.drain<void>();
      client.close(force: true);
    } on Object {
      // Kikite not running; MPRIS state will refresh on next poll.
    }
  }
}

@Provides(ShellSurface)
final class KikiteDesktopWidget implements ShellSurface {
  const KikiteDesktopWidget();

  @override
  String get id => 'denial_kikite.desktop_widget';

  @override
  ShellSurfaceLayer get layer => ShellSurfaceLayer.desktop;

  @override
  ShellSurfacePlacement? place(ShellSurfaceEnvironment environment) {
    if (!environment.isMainOutput) return null;
    return ShellSurfacePlacement(
      bounds: Rect.fromLTWH(
        environment.workArea.left + 24,
        environment.workArea.top + 24,
        280,
        96,
      ),
      visible: !environment.locked && !environment.wallpaperSelectorVisible,
      occupiesDesktop: true,
    );
  }

  @override
  Widget build(BuildContext context, {required ShellSurfaceContext surface}) =>
      const KikiteNowPlaying();
}

@Provides(ShellDashboardCard)
final class KikiteDashboardCard implements ShellDashboardCard {
  const KikiteDashboardCard();

  @override
  String get id => 'denial_kikite.dashboard_card';

  @override
  Widget build(BuildContext context) => const KikiteNowPlaying(compact: true);
}

@Provides(ShellLockWidget)
final class KikiteLockWidget implements ShellLockWidget {
  const KikiteLockWidget();

  @override
  String get id => 'denial_kikite.lock_widget';

  @override
  Alignment? alignment({required bool phone}) =>
      phone ? null : Alignment.bottomCenter;

  @override
  Widget build(BuildContext context) =>
      const Padding(padding: EdgeInsets.all(24), child: KikiteNowPlaying());
}

@Provides(ShellWindowRules)
final class KikiteWindowRules implements ShellWindowRules {
  const KikiteWindowRules();

  @override
  List<WindowRule> watch(WidgetRef ref) => const [
    WindowRule(appId: _kikiteAppId, floating: true, size: Size(1100, 720)),
  ];
}

@Provides(ShellStatusMark)
final class KikiteStatusMark implements ShellStatusMark {
  const KikiteStatusMark();

  @override
  String get id => 'denial_kikite.status_mark';

  @override
  StatusMarkState? watch(BuildContext context, WidgetRef ref) {
    final media = ShellServicesScope.of(context).media;
    return ref.watch(media).maybeWhen(
      data: (state) {
        if (!state.available || state.serviceName != _kikiteService) {
          return null;
        }
        return StatusMarkState(
          icon: state.playing ? Icons.music_note : Icons.music_off,
          label: state.playing ? 'Kikite playing' : 'Kikite paused',
        );
      },
      orElse: () => null,
    );
  }
}

/// Kikite's default loopback IPC port, from `lib/core/desktop/kikite_ipc_server.dart`.
/// Discovery file and `KIKITE_IPC_URL` override this when Kikite falls back to
/// an ephemeral port.
const int _kikiteIpcPort = 47823;

String _kikiteIpcBaseUrl() {
  final env = Platform.environment;
  final explicit = env['KIKITE_IPC_URL']?.trim();
  if (explicit != null && explicit.isNotEmpty) return explicit;
  final xdg = env['XDG_RUNTIME_DIR']?.trim();
  final dir = xdg != null && xdg.isNotEmpty
      ? '$xdg/kikite'
      : '${env['HOME']?.trim() ?? ''}/.cache/kikite';
  if (dir.isEmpty || dir == '/.cache/kikite') return 'http://127.0.0.1:$_kikiteIpcPort';
  try {
    final decoded = jsonDecode(File('$dir/ipc.json').readAsStringSync());
    if (decoded is Map && decoded['url'] is String) return decoded['url'] as String;
  } on Object {
    // Fall through to default port.
  }
  return 'http://127.0.0.1:$_kikiteIpcPort';
}

/// Synced-lyrics overlay fed by Kikite's loopback IPC server (Protocol v1,
/// see kikite `docs/ipc.md`). Streams `/events` SSE for state changes and
/// interpolates position client-side from `positionUpdatedAtMs`.
@Provides(ShellSurface)
final class KikiteLyricsOverlay implements ShellSurface {
  const KikiteLyricsOverlay();

  @override
  String get id => 'denial_kikite.lyrics_overlay';

  @override
  ShellSurfaceLayer get layer => ShellSurfaceLayer.aboveWindows;

  @override
  ShellSurfacePlacement? place(ShellSurfaceEnvironment environment) {
    if (!environment.isMainOutput) return null;
    return ShellSurfacePlacement(
      bounds: Rect.fromLTWH(
        environment.workArea.left + environment.workArea.width - 380,
        environment.workArea.top + 24,
        356,
        420,
      ),
      visible: !environment.locked && !environment.wallpaperSelectorVisible,
    );
  }

  @override
  Widget build(BuildContext context, {required ShellSurfaceContext surface}) =>
      const _LyricsOverlayBody();
}

/// Cover-art visualizer surface fed by Kikite's `/cover` endpoint.
@Provides(ShellSurface)
final class KikiteCoverVisualizer implements ShellSurface {
  const KikiteCoverVisualizer();

  @override
  String get id => 'denial_kikite.cover_visualizer';

  @override
  ShellSurfaceLayer get layer => ShellSurfaceLayer.desktop;

  @override
  ShellSurfacePlacement? place(ShellSurfaceEnvironment environment) {
    if (!environment.isMainOutput) return null;
    return ShellSurfacePlacement(
      bounds: Rect.fromLTWH(
        environment.workArea.left + environment.workArea.width - 260,
        environment.workArea.top + environment.workArea.height - 284,
        236,
        260,
      ),
      visible: !environment.locked && !environment.wallpaperSelectorVisible,
    );
  }

  @override
  Widget build(BuildContext context, {required ShellSurfaceContext surface}) =>
      const _CoverVisualizerBody();
}

class _CoverVisualizerBody extends StatefulWidget {
  const _CoverVisualizerBody();

  @override
  State<_CoverVisualizerBody> createState() => _CoverVisualizerBodyState();
}

class _CoverVisualizerBodyState extends State<_CoverVisualizerBody> {
  HttpClient? _client;
  StreamSubscription<String>? _events;
  Uint8List? _coverBytes;
  String? _trackId;

  @override
  void initState() {
    super.initState();
    _connect();
  }

  Future<void> _connect() async {
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 2);
    _client = client;
    try {
      final request = await client.getUrl(
        Uri.parse('${_kikiteIpcBaseUrl()}/events'),
      );
      final response = await request.close();
      if (response.statusCode != HttpStatus.ok || !mounted) {
        client.close(force: true);
        return;
      }
      _events = response
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .listen(_onSseLine, onError: (Object _) {});
    } on Object {
      client.close(force: true);
    }
  }

  void _onSseLine(String line) {
    if (!line.startsWith('data: ')) return;
    final decoded = jsonDecode(line.substring(6));
    if (decoded is! Map<String, dynamic>) return;
    final trackId = (decoded['track'] as Map?)?['id'] as String?;
    if (trackId == null || trackId == _trackId) return;
    _trackId = trackId;
    unawaited(_loadCover(trackId));
  }

  Future<void> _loadCover(String trackId) async {
    final client = _client;
    if (client == null) return;
    try {
      final request = await client.getUrl(
        Uri.parse('${_kikiteIpcBaseUrl()}/cover?trackId=${Uri.encodeComponent(trackId)}'),
      );
      final response = await request.close();
      if (response.statusCode != HttpStatus.ok || !mounted) return;
      final bytes = <int>[];
      await for (final chunk in response) {
        bytes.addAll(chunk);
      }
      if (!mounted || bytes.isEmpty) return;
      setState(() => _coverBytes = Uint8List.fromList(bytes));
    } on Object {
      // Cover unavailable; keep previous or empty.
    }
  }

  @override
  void dispose() {
    _events?.cancel();
    _client?.close(force: true);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final bytes = _coverBytes;
    if (bytes == null) return const SizedBox.shrink();
    return Image.memory(
      bytes,
      fit: BoxFit.cover,
      width: 236,
      height: 236,
      gaplessPlayback: true,
    );
  }
}

class _LyricsOverlayBody extends StatefulWidget {
  const _LyricsOverlayBody();

  @override
  State<_LyricsOverlayBody> createState() => _LyricsOverlayBodyState();
}

class _LyricsOverlayBodyState extends State<_LyricsOverlayBody> {
  HttpClient? _client;
  StreamSubscription<String>? _events;
  Timer? _ticker;
  Map<String, dynamic>? _state;
  List<_LyricLine> _lines = const [];
  String? _trackId;

  @override
  void initState() {
    super.initState();
    _connect();
  }

  Future<void> _connect() async {
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 2);
    _client = client;
    try {
      final request = await client.getUrl(
        Uri.parse('${_kikiteIpcBaseUrl()}/events'),
      );
      final response = await request.close();
      if (response.statusCode != HttpStatus.ok || !mounted) {
        client.close(force: true);
        return;
      }
      _events = response
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .listen(_onSseLine, onError: (Object _) {});
    } on Object {
      client.close(force: true);
    }
  }

  void _onSseLine(String line) {
    if (!line.startsWith('data: ')) return;
    final decoded = jsonDecode(line.substring(6));
    if (decoded is! Map<String, dynamic>) return;
    setState(() => _state = decoded);
    final trackId = (decoded['track'] as Map?)?['id'] as String?;
    if (trackId == null || trackId == _trackId) return;
    _trackId = trackId;
    unawaited(_loadLyrics(trackId));
  }

  Future<void> _loadLyrics(String trackId) async {
    final raw = await _getJson('/lyrics?trackId=${Uri.encodeComponent(trackId)}');
    if (!mounted) return;
    setState(() => _lines = _asLines(raw));
  }

  static List<_LyricLine> _asLines(Object? raw) {
    if (raw is! List) return const [];
    final lines = <_LyricLine>[];
    for (final doc in raw.whereType<Map>()) {
      final offsetMs = (doc['offset'] as num?)?.toInt() ?? 0;
      for (final entry in (doc['line'] as List? ?? const []).whereType<Map>()) {
        final start = (entry['start'] as num?)?.toInt();
        final value = entry['value'] as String?;
        if (start == null || value == null || value.trim().isEmpty) continue;
        lines.add(_LyricLine(start + offsetMs, value.trim()));
      }
    }
    lines.sort((a, b) => a.startMs.compareTo(b.startMs));
    return lines;
  }

  Future<Object?> _getJson(String path) async {
    final client = _client;
    if (client == null) return null;
    try {
      final request = await client.getUrl(
        Uri.parse('${_kikiteIpcBaseUrl()}$path'),
      );
      final response = await request.close();
      if (response.statusCode != HttpStatus.ok) return null;
      return jsonDecode(await response.transform(utf8.decoder).join());
    } on Object {
      return null;
    }
  }

  Duration _livePosition() {
    final state = _state;
    if (state == null) return Duration.zero;
    final base = (state['positionMs'] as num?)?.toInt() ?? 0;
    final updated = (state['positionUpdatedAtMs'] as num?)?.toInt() ?? 0;
    final speed = (state['speed'] as num?)?.toDouble() ?? 1.0;
    if (state['playing'] != true || updated == 0) {
      return Duration(milliseconds: base);
    }
    final elapsed =
        (DateTime.now().millisecondsSinceEpoch - updated) * speed;
    final duration = (state['durationMs'] as num?)?.toInt();
    final ms = base + elapsed.round();
    return Duration(
      milliseconds: duration != null && duration > 0
          ? ms.clamp(0, duration)
          : ms.clamp(0, 1 << 31),
    );
  }

  @override
  void dispose() {
    _events?.cancel();
    _ticker?.cancel();
    _client?.close(force: true);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final track = _state?['track'] as Map?;
    final title = (track?['title'] as String?) ?? 'Kikite';
    final artist = (track?['artist'] as String?) ?? '';
    final position = _livePosition();
    final activeIndex = _lines.lastIndexWhere((l) => l.startMs <= position.inMilliseconds);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title, maxLines: 1, overflow: TextOverflow.ellipsis),
        if (artist.isNotEmpty)
          Text(artist, maxLines: 1, overflow: TextOverflow.ellipsis),
        const SizedBox(height: 8),
        Expanded(
          child: ListView.builder(
            itemCount: _lines.length,
            itemBuilder: (context, index) => Padding(
              padding: const EdgeInsets.symmetric(vertical: 2),
              child: Text(
                _lines[index].text,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: index == activeIndex
                    ? Theme.of(context).textTheme.titleMedium
                    : null,
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class _LyricLine {
  const _LyricLine(this.startMs, this.text);

  final int startMs;
  final String text;
}

@Provides(ShellQuickTile)
final class KikiteQuickTile implements ShellQuickTile {
  const KikiteQuickTile();

  @override
  String get id => 'denial_kikite.quick_tile';

  @override
  QuickTileState? watch(BuildContext context, WidgetRef ref) {
    final media = ShellServicesScope.of(context).media;
    return ref.watch(media).maybeWhen(
      data: (state) {
        if (!state.available || state.serviceName != _kikiteService) {
          return null;
        }
        return QuickTileState(
          icon: state.playing ? Icons.music_note : Icons.music_off,
          title: 'Kikite',
          subtitle: state.title.isEmpty ? null : state.title,
          active: state.playing,
        );
      },
      orElse: () => null,
    );
  }

  @override
  void activate(WidgetRef ref) {
    unawaited(_sendControl('togglePlayPause'));
  }
}

@Provides(ShellAction)
final class KikitePlayPauseAction implements ShellAction {
  const KikitePlayPauseAction();

  @override
  String get id => 'denial_kikite.play_pause';

  @override
  String get provider => 'denial_kikite';

  @override
  String label(BuildContext context) => 'Kikite: Play/Pause';

  @override
  String description(BuildContext context) =>
      'Toggle playback in Kikite';

  @override
  Future<void> invoke(ShellActionContext context) async {
    await _sendControl('togglePlayPause');
  }
}

@Provides(ShellAction)
final class KikiteNextAction implements ShellAction {
  const KikiteNextAction();

  @override
  String get id => 'denial_kikite.next';

  @override
  String get provider => 'denial_kikite';

  @override
  String label(BuildContext context) => 'Kikite: Next Track';

  @override
  String description(BuildContext context) =>
      'Skip to next track in Kikite';

  @override
  Future<void> invoke(ShellActionContext context) async {
    await _sendControl('next');
  }
}

@Provides(ShellAction)
final class KikitePreviousAction implements ShellAction {
  const KikitePreviousAction();

  @override
  String get id => 'denial_kikite.previous';

  @override
  String get provider => 'denial_kikite';

  @override
  String label(BuildContext context) => 'Kikite: Previous Track';

  @override
  String description(BuildContext context) =>
      'Go to previous track in Kikite';

  @override
  Future<void> invoke(ShellActionContext context) async {
    await _sendControl('previous');
  }
}

Future<void> _sendControl(String action) async {
  try {
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 2);
    final request = await client.postUrl(
      Uri.parse('${_kikiteIpcBaseUrl()}/control'),
    );
    request.headers.set(HttpHeaders.contentTypeHeader, 'application/json');
    request.write(jsonEncode({'action': action}));
    final response = await request.close();
    await response.drain<void>();
    client.close(force: true);
  } on Object {
    // Kikite not running; MPRIS state will refresh on next poll.
  }
}

@Provides(ShellLauncherSource)
final class KikiteLauncherSource implements ShellLauncherSource {
  const KikiteLauncherSource();

  @override
  String get id => 'denial_kikite.launcher_source';

  @override
  Future<List<LauncherResult>> search(String query) async {
    try {
      final client = HttpClient()..connectionTimeout = const Duration(seconds: 2);
      final request = await client.getUrl(
        Uri.parse('${_kikiteIpcBaseUrl()}/search?q=${Uri.encodeComponent(query)}'),
      );
      final response = await request.close();
      if (response.statusCode != HttpStatus.ok) return const [];
      final decoded = jsonDecode(await response.transform(utf8.decoder).join());
      client.close(force: true);
      if (decoded is! List) return const [];
      return [
        for (final item in decoded.whereType<Map>())
          LauncherResult(
            id: 'kikite:${item['id']}',
            name: '${item['title']} — ${item['artist']}',
            buildIcon: (_) => const Icon(Icons.music_note),
            onActivate: () => unawaited(
              _sendControlWithTrack('playTrack', item['id'] as String),
            ),
          ),
      ];
    } on Object {
      return const [];
    }
  }
}

Future<void> _sendControlWithTrack(String action, String trackId) async {
  try {
    final client = HttpClient()..connectionTimeout = const Duration(seconds: 2);
    final request = await client.postUrl(
      Uri.parse('${_kikiteIpcBaseUrl()}/control'),
    );
    request.headers.set(HttpHeaders.contentTypeHeader, 'application/json');
    request.write(jsonEncode({'action': action, 'trackId': trackId}));
    final response = await request.close();
    await response.drain<void>();
    client.close(force: true);
  } on Object {
    // Kikite not running.
  }
}