// A small notes app for the mobile recipe example (specs/notes-app/spec.md). Replace lib/main.dart of a fresh `flutter create` project with this file.
// The recipe finds each widget by its accessibility id: the text a Text shows, or the label of a Semantics. The Add button adds "Note 1", "Note 2", ...
// There is no text field on purpose: Flutter exposes the label of a TextField to Android as a hint, not as an accessibility id, so a recipe cannot find it.
import 'package:flutter/material.dart';

void main() => runApp(const NotesApp());

class NotesApp extends StatelessWidget {
  const NotesApp({super.key});

  @override
  Widget build(BuildContext context) => MaterialApp(
        title: 'Notes',
        theme: ThemeData(useMaterial3: true),
        home: const NotesPage(),
      );
}

class Note {
  Note(this.text);
  final String text;
  bool done = false;
}

class NotesPage extends StatefulWidget {
  const NotesPage({super.key});

  @override
  State<NotesPage> createState() => _NotesPageState();
}

class _NotesPageState extends State<NotesPage> {
  final _notes = <Note>[];
  var _next = 1;

  void _add() => setState(() => _notes.add(Note('Note ${_next++}')));

  @override
  Widget build(BuildContext context) {
    final count = _notes.length;
    return Scaffold(
      appBar: AppBar(title: const Text('Notes')),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Semantics(
              label: 'add-button',
              button: true,
              excludeSemantics: true,
              child: FilledButton(onPressed: _add, child: const Text('Add')),
            ),
            const SizedBox(height: 16),
            Text(count == 1 ? '1 note' : '$count notes'),
            const SizedBox(height: 8),
            if (_notes.isEmpty) const Text('No notes yet'),
            for (final note in _notes)
              Row(children: [
                Semantics(
                  label: 'toggle-done',
                  button: true,
                  excludeSemantics: true,
                  child: Checkbox(value: note.done, onChanged: (v) => setState(() => note.done = v ?? false)),
                ),
                Expanded(child: Text(note.done ? '${note.text} (done)' : note.text)),
                Semantics(
                  label: 'delete',
                  button: true,
                  excludeSemantics: true,
                  child: IconButton(icon: const Icon(Icons.delete), onPressed: () => setState(() => _notes.remove(note))),
                ),
              ]),
          ],
        ),
      ),
    );
  }
}
