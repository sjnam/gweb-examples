# Makefile for building the GWEB examples.
#
# Each example lives in a directory of its own name (<name>/<name>.gw). An
# example that belongs to another one may sit below that example's directory
# (<name>/<sub>/<sub-name>.gw). This one file builds them all, so call it from
# the repository root.
#
#   make <name>     # <name>/<name>.gw -> <name>/<name>.go(s), <name>/<name>.pdf
#                   #   e.g. make ziptree
#   make <change>   # <name>/<change>.ch variant -> the same in <name>/<change>/
#                   #   e.g. make wordcube-par
#   make all        # every example (except the change-file variants)
#   make clean      # remove intermediate files and change-file variants
#                   #   (the .go and .pdf files stay)
#
# The .go and .pdf files of the examples are tracked by git, so that they can be
# read and run without building. When you edit a .gw file, rebuild and commit
# them together.
#
# Examples and change files are found by scanning */*.gw, */*/*.gw, and */*.ch,
# so adding a new example never requires editing this file. No .gw file is
# created in the output directory of a change-file variant (<name>/<change>/),
# so nothing from there mixes into */*/*.gw. To track the .go and .pdf of a
# sub-example, though, add a line for each to .gitignore.
#
# Typesetting uses luatex alone. Documents with figures (\input luamplib.sty)
# require luatex---luamplib uses \directlua, so it does not run under
# pdftex---and every document here except pipe-organ has figures. Pipe-organ,
# which has none, is typeset with luatex too, to keep a single rule. The macro
# file gwebmac.tex is found automatically in the installed texmf tree.
#
# There is nothing to make separately for the figures: luamplib runs MetaPost
# itself during typesetting. The figures are written right inside the .gw files;
# only helpers shared by two documents and coordinates output by a program are
# kept in <name>.mp and read with `input <name>;`. That is why luatex runs
# inside the example directory.

GTANGLE ?= gtangle
GWEAVE  ?= gweave
# Don't name it TEX: that is a built-in make variable (TEX=tex), so ?= would
# have no effect.
LUATEX  ?= luatex

GWFILES := $(wildcard */*.gw */*/*.gw)
NAMES   := $(notdir $(basename $(GWFILES)))
EXDIRS  := $(patsubst %/,%,$(dir $(GWFILES)))
CHFILES := $(wildcard */*.ch)

# In the name of a change-file variant's output directory, commas become `_`
# (back-20q-backmod9,15 -> ..._15). A Go import path cannot contain a comma, so
# a single such directory would stop `go vet ./...` altogether.
comma  := ,
outdir  = $(subst $(comma),_,$1)

.PHONY: help all clean $(NAMES) $(notdir $(CHFILES:.ch=))
.DEFAULT_GOAL := help

help:
	@echo 'usage:'
	@echo '  make <name>     # <name>/<name>.go(s) + <name>/<name>.pdf   (e.g. make ziptree)'
	@echo '  make <change>   # <change>.ch variant -> <name>/<change>/   (e.g. make wordcube-par)'
	@echo '  make all        # every example'
	@echo '  make clean      # remove intermediate files and change-file variants (.go and .pdf stay)'

all: $(NAMES)

# Example $2 in directory $1. Gtangle and gweave write their output to the
# directory of the input file, and @i also looks relative to that directory
# (@i ../types.gw, or @i ../../types.gw for a sub-example).
define example-rules
$2: $1/$2.go $1/$2.pdf

$1/$2.go: $1/$2.gw types.gw $(wildcard $1/*.mp)
	$(GTANGLE) $$<

$1/$2.pdf: $1/$2.gw types.gw $(wildcard $1/*.mp)
	$(GWEAVE) $$<
	cd $1 && $(LUATEX) $2.tex </dev/null
endef

# Change-file variant: apply $1/$2.ch to example $1. Gtangle and gweave take the
# output name from the .gw, not the .ch, so building in the same place would
# overwrite the original <name>.go. So we build in a subdirectory; but luatex
# must run in the example directory to find the .mp and data files, so only its
# output is sent there, with -output-directory.
define change-rules
$2: $1/$(call outdir,$2)/$1.go $1/$(call outdir,$2)/$1.pdf

$1/$(call outdir,$2)/$1.go: $1/$1.gw types.gw $1/$2.ch
	@mkdir -p $$(@D)
	$(GTANGLE) -o $$(@D) $$< $1/$2.ch

$1/$(call outdir,$2)/$1.pdf: $1/$1.gw types.gw $1/$2.ch $(wildcard $1/*.mp)
	@mkdir -p $$(@D)
	$(GWEAVE) -o $$(@D) $$< $1/$2.ch
	cd $1 && $(LUATEX) -output-directory=$(call outdir,$2) $(call outdir,$2)/$1.tex </dev/null
endef

$(foreach f,$(GWFILES),$(eval $(call example-rules,$(patsubst %/,%,$(dir $f)),$(notdir $(f:.gw=)))))
$(foreach f,$(CHFILES),$(eval $(call change-rules,$(patsubst %/,%,$(dir $f)),$(notdir $(f:.ch=)))))

# Remove only intermediate files and change-file variants. The .go and .pdf
# files of the examples are tracked, so they stay (to force a rebuild, use
# make -B <name>). Of the woven output, only <name>/<name>.tex is removed:
# sweeping away `*.tex` would also take any hand-written .tex file with it.
clean:
	rm -f $(foreach e,log toc idx scn dvi out mpx,$(addsuffix /*.$e,$(EXDIRS)))
	rm -f $(GWFILES:.gw=.tex)
	rm -rf $(foreach f,$(CHFILES),$(dir $f)$(call outdir,$(notdir $(f:.ch=))))
