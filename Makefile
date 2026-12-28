# Copyright The envconfig Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

test:
	@go test \
		-count=1 \
		-race \
		-shuffle=on \
		-timeout=10m \
		./...
.PHONY: test

FUZZTIME ?= 30s

# Go can only fuzz one target at a time.
fuzz:
	@targets="$$(go test -list=^Fuzz .)" || { echo "$${targets}"; exit 1; }; \
	for target in $$(echo "$${targets}" | grep ^Fuzz); do \
		go test \
			-fuzz="^$${target}$$" \
			-fuzztime="$(FUZZTIME)" \
			-run='^$$' \
			. || failed=1; \
	done; \
	exit "$${failed:-0}"
.PHONY: fuzz
