package dialog

import (
	"errors"
	"strings"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
)

// ErrCancelled is returned when the user closes a file dialog without choosing.
var ErrCancelled = errors.New("dialog: cancelled")

// FileFilter offers files with certain extensions.
type FileFilter struct {
	Name       string   // for example "Images"
	Extensions []string // for example "png", "jpg"
}

// FileOptions configures a file dialog. The zero value shows all files.
type FileOptions struct {
	Title     string
	Directory string // initial directory
	FileName  string // suggested name, used by SaveFile
	Filters   []FileFilter
}

// OpenFile asks for one existing file.
func OpenFile(options FileOptions) (string, error) {
	return first(choose(options, fltk_bridge.NativeFileChooser_BROWSE_FILE))
}

// OpenFiles asks for one or more existing files.
func OpenFiles(options FileOptions) ([]string, error) {
	return choose(options, fltk_bridge.NativeFileChooser_BROWSE_MULTI_FILE)
}

// OpenDirectory asks for an existing directory.
func OpenDirectory(options FileOptions) (string, error) {
	return first(choose(options, fltk_bridge.NativeFileChooser_BROWSE_DIRECTORY))
}

// SaveFile asks where to save. The dialog confirms before it returns the path
// of an existing file. SaveFile does not write anything.
func SaveFile(options FileOptions) (string, error) {
	return first(choose(options, fltk_bridge.NativeFileChooser_BROWSE_SAVE_FILE))
}

func first(paths []string, err error) (string, error) {
	if err != nil {
		return "", err
	}
	return paths[0], nil
}

func choose(options FileOptions, kind fltk_bridge.NativeFileChooserType) ([]string, error) {
	chooser := newChooser(options, kind)
	defer chooser.Destroy()
	switch chooser.Show() {
	case 0:
		if paths := chooser.Filenames(); len(paths) > 0 {
			return paths, nil
		}
		return nil, ErrCancelled
	case 1:
		return nil, ErrCancelled
	default:
		return nil, errors.New("dialog: " + chooser.ErrorMessage())
	}
}

func newChooser(options FileOptions, kind fltk_bridge.NativeFileChooserType) *fltk_bridge.NativeFileChooser {
	chooser := fltk_bridge.NewNativeFileChooser()
	chooser.SetType(kind)
	if options.Title != "" {
		chooser.SetTitle(options.Title)
	}
	if options.Directory != "" {
		chooser.SetDirectory(options.Directory)
	}
	if kind == fltk_bridge.NativeFileChooser_BROWSE_SAVE_FILE {
		chooser.SetOptions(fltk_bridge.NativeFileChooser_SAVEAS_CONFIRM |
			fltk_bridge.NativeFileChooser_NEW_FOLDER | fltk_bridge.NativeFileChooser_USE_FILTER_EXT)
		if options.FileName != "" {
			chooser.SetPresetFile(options.FileName)
		}
	}
	if filter := filterPattern(options.Filters); filter != "" {
		chooser.SetFilter(filter)
	}
	return chooser
}

// filterPattern builds the FLTK form: one "name<tab>pattern" line per filter.
func filterPattern(filters []FileFilter) string {
	var lines []string
	for _, filter := range filters {
		var extensions []string
		for _, extension := range filter.Extensions {
			if extension = strings.TrimLeft(extension, "*."); extension != "" {
				extensions = append(extensions, extension)
			}
		}
		pattern := "*"
		if len(extensions) == 1 {
			pattern = "*." + extensions[0]
		} else if len(extensions) > 1 {
			pattern = "*.{" + strings.Join(extensions, ",") + "}"
		}
		name := strings.NewReplacer("\t", " ", "\n", " ").Replace(filter.Name)
		lines = append(lines, name+"\t"+pattern)
	}
	return strings.Join(lines, "\n")
}
