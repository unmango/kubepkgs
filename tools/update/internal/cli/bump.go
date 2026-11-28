package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/unmango/kubepkgs/tools/update/internal/ghclient"
	"github.com/unmango/kubepkgs/tools/update/internal/nixtool"
	"github.com/unmango/kubepkgs/tools/update/internal/schema"
)

const minorTarget = "kubernetes-minor"

// ErrUnbuildable is a bump whose result does not build.
var ErrUnbuildable = errors.New("bump does not build")

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Print every name bump accepts, one per line",
		RunE: func(cmd *cobra.Command, _ []string) error {
			root, err := resolveRepoRoot()
			if err != nil {
				return err
			}
			f, err := schema.Load(packagesPath(root))
			if err != nil {
				return err
			}
			names := append([]string{kubernetesTarget, minorTarget}, f.SigNames()...)
			for _, name := range append(names, f.DepNames()...) {
				fmt.Fprintln(cmd.OutOrStdout(), name)
			}
			return nil
		},
	}
}

func newBumpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "bump <name>",
		Short: "Bump one package to its latest release and build it",
		Long: "Bump one package to its latest release and build it, for unmango/ci's package-updates.yml.\n\n" +
			kubernetesTarget + " bumps every minor's patch version and " + minorTarget + " runs add-minor. " +
			"The last line of stdout is the bump's title. A bump that does not build exits 3.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := resolveRepoRoot()
			if err != nil {
				return err
			}
			// A relative flake reference would name a registry entry.
			if root, err = filepath.Abs(root); err != nil {
				return err
			}
			gh, err := ghclient.NewFromEnv()
			if err != nil {
				return err
			}
			ctx, name, path, stderr := cmd.Context(), args[0], packagesPath(root), cmd.ErrOrStderr()

			before, err := schema.Load(path)
			if err != nil {
				return err
			}
			switch name {
			case minorTarget:
				err = runAddMinor(ctx, gh, root, "", false, false, stderr)
			default:
				err = runFetchVersions(ctx, gh, path, []string{name}, false, stderr)
			}
			if err != nil {
				return err
			}
			target := name
			if name == minorTarget {
				target = kubernetesTarget
			}
			if err := runGenerateHashes(ctx, gh, path, []string{target}, false, false, stderr); err != nil {
				return err
			}

			after, err := schema.Load(path)
			if err != nil {
				return err
			}
			title, prefixes := describeBump(before, after, name)
			if title == "" {
				return nil
			}
			fmt.Fprintln(cmd.OutOrStdout(), title)

			if target != kubernetesTarget {
				// A failure leaves the placeholder vendorHash, which never builds.
				if err := runVendorHashes(ctx, path, []string{target}, nil, false, stderr); err != nil {
					return fmt.Errorf("%w: %w", ErrUnbuildable, err)
				}
			}

			system, err := nixtool.CurrentSystem(ctx)
			if err != nil {
				return err
			}
			names, err := nixtool.CheckNames(ctx, root, system)
			if err != nil {
				return err
			}
			var attrs []string
			for _, check := range selectChecks(names, prefixes) {
				attrs = append(attrs, fmt.Sprintf("%s#checks.%s.%q", root, system, check))
			}
			// A bare nix build would build packages.default instead.
			if len(attrs) == 0 {
				return fmt.Errorf("bump: no check matches %v", prefixes)
			}
			if err := nixtool.Build(ctx, stderr, attrs...); err != nil {
				return fmt.Errorf("%w: %w", ErrUnbuildable, err)
			}
			return nil
		},
	}
}

// describeBump titles the change name's bump made between before and after,
// and returns the prefixes of the checks that build it.
func describeBump(before, after *schema.File, name string) (title string, prefixes []string) {
	var changes []string
	switch name {
	case minorTarget:
		for _, minor := range after.Supported {
			if !slices.Contains(before.Supported, minor) {
				changes = append(changes, "track "+after.Kubernetes[minor].Version)
				prefixes = append(prefixes, "core-"+minor)
			}
		}
		for _, minor := range before.Supported {
			if !slices.Contains(after.Supported, minor) {
				changes = append(changes, "retire "+minor)
			}
		}
		// add-minor rewrites the README.
		prefixes = append(prefixes, "consistency")
		name = kubernetesTarget
	case kubernetesTarget:
		for _, minor := range after.Supported {
			from, to := before.Kubernetes[minor].Version, after.Kubernetes[minor].Version
			if from != to {
				changes = append(changes, from+" -> "+to)
				prefixes = append(prefixes, "core-"+minor)
			}
		}
	default:
		old, _ := before.Sig(name)
		for roster, sig := range after.Packages {
			if sig.Name != name {
				continue
			}
			for _, minor := range after.Supported {
				from, to := old.Minors[minor], sig.Minors[minor]
				check := strings.TrimSuffix(roster, "s") + "-" + name + "-" + to
				if from != to && !slices.Contains(prefixes, check) {
					changes = append(changes, from+" -> "+to)
					prefixes = append(prefixes, check)
				}
			}
		}
	}
	if len(changes) == 0 {
		return "", nil
	}
	return name + ": " + strings.Join(changes, ", "), prefixes
}

// selectChecks keeps the names equal to a prefix or extending it past a dash.
func selectChecks(names, prefixes []string) []string {
	var selected []string
	for _, name := range names {
		for _, p := range prefixes {
			if name == p || strings.HasPrefix(name, p+"-") {
				selected = append(selected, name)
				break
			}
		}
	}
	return selected
}
