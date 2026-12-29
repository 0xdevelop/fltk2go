#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source ./git_tag.sh
sdk=true
keep=2
repo="repos/$GITHUB_REPOSITORY"
sha=$(git rev-parse HEAD)
version=$(release_version < "$config")
files=(
    "fltk2go_examples_release_${version}_darwin_universal.dmg"
    "fltk2go_examples_test_${version}_darwin_universal.dmg"
    "fltk2go_examples_release_${version}_windows_amd64.zip"
    "fltk2go_examples_test_${version}_windows_amd64.zip"
    "fltk2go_examples_release_${version}_linux_amd64.zip"
    "fltk2go_examples_test_${version}_linux_amd64.zip"
    "fltk2go_examples_release_${version}_linux_arm64.zip"
    "fltk2go_examples_test_${version}_linux_arm64.zip"
)
[[ $GITHUB_REF == "refs/heads/$branch" && ${TARGET_SHA:-$GITHUB_SHA} == "$sha" ]] || exit 1

release_source() {
    base=$(git log --first-parent -1 --format=%H --diff-filter=A -- "changelog/$version.md")
    [[ -n $base && -s changelog/$version.md ]] || exit 1
    release_marker "$(git log -1 --format=%s "$base")" "$version" || { echo "升版标题不合格 $base" >&2; exit 1; }
    prior=$(git show "$base^:$config" | release_version)
    release_newer "$prior" "$version" || exit 1
    [[ $(git show "$base:$config" | release_version) == "$version" ]] || exit 1
    [[ $sdk == true || $base == "$sha" ]] || exit 1
}

release_draft() {
    local ids
    ids=$(gh api --paginate "$repo/releases?per_page=100" |
        jq -r --arg t "$draft" --arg s "$sha" '.[] | select(.draft and .tag_name==$t and .target_commitish==$s) | .id') || return 1
    if [[ -z $ids ]]; then
        ids=$(gh api -X POST "$repo/releases" -f tag_name="$draft" -f target_commitish="$sha" \
            -f name="$version" -F body=@"changelog/$version.md" -F draft=true --jq .id) || return 1
    fi
    [[ $ids =~ ^[0-9]+$ ]] && echo "$ids"
}

release_prepare() {
    if [[ $OPERATION == latest || $OPERATION == cleanup ]] ||
       { [[ $OPERATION == full ]] && git show-ref --verify --quiet "refs/tags/$version"; }; then
        sha=$(git rev-parse "refs/tags/$version")
        git merge-base --is-ancestor "$sha" HEAD
        [[ $(git show "$sha:$config" | release_version) == "$version" ]] || exit 1
    else
        if [[ $OPERATION == full ]]; then
            release_source
            release_retry git fetch --quiet --no-tags origin "$branch"
            head=$(git rev-parse FETCH_HEAD)
            git merge-base --is-ancestor "$sha" "$head"
            git diff --quiet "$sha" "$head" -- ".github/scripts/fltk.sh" "$config" .github/release.sh git_tag.sh
            git checkout -q --detach "$head"
            bash .github/scripts/fltk.sh pin "$base" "$head"
            sha=$head
            draft="draft-$GITHUB_RUN_ID-$sha"
            id=$(release_retry release_draft)
            echo "draft=$id" >> "$GITHUB_OUTPUT"
        fi
        echo "build=true" >> "$GITHUB_OUTPUT"
    fi
    echo "sha=$sha" >> "$GITHUB_OUTPUT"
}

release_hash() {
    if command -v sha256sum >/dev/null; then sha256sum -b
    else shasum -a 256 -b; fi < "$1" | cut -d' ' -f1
}

release_upload() {
    local info id
    info=$(gh api "$repo/releases/$DRAFT_ID" | jq -b -ce --arg t "$draft" --arg s "$sha" --arg f "$file" '
        select(.draft and .tag_name==$t and .target_commitish==$s) | [.assets[] | select(.name==$f)]') || return 1
    if [[ $info != '[]' ]]; then
        id=$(jq -b -er '.[0].id' <<< "$info") || return 1
        if jq -b -e --arg h "$hash" '.[0] | .state=="uploaded" and .digest==("sha256:"+$h)' <<< "$info" >/dev/null; then
            if ! jq -b -e '.[0] | ((.label // "") == "" or .label == .name)' <<< "$info" >/dev/null; then
                gh api -X PATCH "$repo/releases/assets/$id" -f label='' --silent || return 1
            fi
            echo "$id"
            return
        fi
        [[ $id =~ ^[0-9]+$ ]] || return 1
        gh api -X DELETE "$repo/releases/assets/$id" --silent || return 1
    fi
    local uploaded
    uploaded=$(gh api -X POST -H 'Content-Type: application/octet-stream' --input "$path" \
        "https://uploads.github.com/$repo/releases/$DRAFT_ID/assets?name=$file") || return 1
    jq -b -er --arg f "$file" --arg h "$hash" '
        select(.name==$f and .state=="uploaded" and .digest==("sha256:"+$h) and
            ((.label // "") == "" or .label == .name)) | .id' <<< "$uploaded"
}

release_download() {
    gh api -H 'Accept: application/octet-stream' "$repo/releases/assets/$1" > "$RUNNER_TEMP/$file" || return 1
    [[ $(release_hash "$RUNNER_TEMP/$file") == "$2" ]] || { echo "回读摘要不一致 $file" >&2; return 1; }
    gh api "$repo/releases/assets/$1" | jq -b -e --arg f "$file" --arg h "$2" '
        .name==$f and .state=="uploaded" and .digest==("sha256:"+$h)' >/dev/null ||
        { echo "附件摘要不一致 $file" >&2; return 1; }
}

release_verify() {
    [[ $OPERATION == full || $OPERATION == verify ]] || exit 1
    for mode in release test; do
        path="examples/build/upload_tmp_dir/fltk2go_examples_${mode}_${version}_${TARGET_OS}_${TARGET_ARCH}.${TARGET_EXT}"
        file=${path##*/}
        [[ -s $path ]] || exit 1
        (unset GH_TOKEN; bash .github/scripts/fltk.sh verify "$mode" "$path")
        if [[ $OPERATION == full ]]; then
            [[ $DRAFT_ID =~ ^[0-9]+$ ]] || exit 1
            hash=$(release_hash "$path")
            id=$(release_retry release_upload)
            [[ $id =~ ^[0-9]+$ ]] || exit 1
            release_retry release_download "$id" "$hash"
            cmp "$path" "$RUNNER_TEMP/$file"
        fi
    done
}

release_refs() {
    refs=$(git ls-remote --refs origin "refs/heads/$branch" refs/tags/latest 'refs/tags/v*') || return 1
    head=$(awk -v ref="refs/heads/$branch" '$2==ref {print $1}' <<< "$refs")
    alias_sha=$(awk '$2=="refs/tags/latest" {print $1}' <<< "$refs")
    tag=$(awk -v ref="refs/tags/$version" '$2==ref {print $1}' <<< "$refs")
    highest=$(awk '$2~/^refs\/tags\/v[0-9]+\.[0-9]+\.[0-9]+$/ {print substr($2,11)}' <<< "$refs" | sort -V | tail -1)
}

release_complete() {
    jq -e --arg v "$version" --arg s "$sha" --arg t "$1" --argjson names "$names" '
        .target_commitish==$s and (.prerelease|not) and
        (if .draft then .tag_name==$t else .tag_name==$v end) and
        ([.assets[].name]|sort)==($names|sort) and
        all(.assets[]; .state=="uploaded" and .size>0 and
            (.digest|test("^sha256:[0-9a-f]{64}$")) and ((.label // "") == "" or .label == .name))' >/dev/null
}

release_promote() {
    local info
    info=$(gh api "$repo/releases/$DRAFT_ID") || return 1
    release_complete "$draft" <<< "$info" || return 1
    if [[ $(jq -r .draft <<< "$info") == false ]]; then return 0; fi
    release_refs || return 1
    [[ $head == "$sha" && -z $tag && $alias_sha == "$previous" ]] || return 1
    [[ -z $highest ]] || release_newer "$highest" "$version" || return 1
    gh api -X PATCH "$repo/releases/$DRAFT_ID" -f tag_name="$version" -f target_commitish="$sha" \
        -F draft=false -f make_latest=true --silent
}

release_latest() {
    published=$(gh api "$repo/releases/latest") || return 1
    release_complete '' <<< "$published" || return 1
    release_refs || return 1
    [[ $tag == "$sha" && $highest == "$version" ]] || return 1
}

release_alias() {
    release_latest || return 1
    if [[ $alias_sha != "$sha" ]]; then
        [[ $alias_sha == "$previous" ]] || return 1
        git push --no-follow-tags --force-with-lease="refs/tags/latest:$previous" origin "$sha:refs/tags/latest" || return 1
    fi
    [[ $(git ls-remote --refs origin refs/tags/latest | cut -f1) == "$sha" ]] || return 1
}

release_publish() {
    release_retry release_refs
    previous=$alias_sha
    if [[ -n $previous ]]; then git merge-base --is-ancestor "$previous" "$sha"; fi
    [[ $head == "$sha" || -z ${DRAFT_ID:-} || $tag == "$sha" ]] || { echo '发布分支已更新' >&2; exit 1; }
    if [[ -n ${DRAFT_ID:-} ]]; then
        [[ $OPERATION == full && $DRAFT_ID =~ ^[0-9]+$ ]] || exit 1
        release_retry release_promote
    else
        release_retry release_latest
        manifest=$(jq -er '.assets[] | [.name,.id,(.digest|ltrimstr("sha256:"))] | @tsv' <<< "$published")
        while read -r file id hash; do
            release_retry release_download "$id" "$hash"
        done <<< "$manifest"
    fi
    release_retry release_alias
}

release_cleanup() {
    release_retry release_latest
    [[ $alias_sha == "$sha" && $keep -ge 2 ]] || exit 1
    jq -e '.draft==false and .prerelease==false' <<< "$published" >/dev/null || exit 1
    release_retry release_read gh api --paginate "$repo/releases?per_page=100" > "$RUNNER_TEMP/releases.json"
    jq -rs --arg v "$version" --argjson names "$names" --argjson keep "$keep" '
          [ .[][] | select((.draft or .prerelease)|not) |
            select(.tag_name|test("^v[0-9]+[.][0-9]+[.][0-9]+$")) |
            .tag_name as $tag | select(([.assets[] | select(.size>0 and .state=="uploaded") | .name]|sort)
              == ($names|map(split($v)|join($tag))|sort)) ]
          | sort_by(.tag_name[1:]|split(".")|map(tonumber)) | reverse
          | if .[0].tag_name!=$v then error("unexpected latest") else .[] | [.tag_name,.id] | @tsv end' "$RUNNER_TEMP/releases.json" > "$RUNNER_TEMP/old.tsv"
    remaining=$keep
    while read -r old id; do
        old_sha=$(awk -v ref="refs/tags/$old" '$2==ref {print $1}' <<< "$refs")
        [[ -n $old_sha ]] || { echo "缺少正式标签 $old" >&2; exit 1; }
        git merge-base --is-ancestor "$old_sha" "$sha"
        if ((remaining > 0)); then remaining=$((remaining - 1)); continue; fi
        [[ $(git ls-remote --refs origin "refs/tags/$old" | cut -f1) == "$old_sha" ]] || exit 1
        gh api -X DELETE "$repo/releases/$id" --silent
        git push --force-with-lease="refs/tags/$old:$old_sha" origin ":refs/tags/$old"
    done < "$RUNNER_TEMP/old.tsv"
    release_stale_drafts || exit 1
}

# 0 可删，1 保留，2 运行读取失败。
release_draft_stale() {
    local row=$1 old=$2 target=$3 run=$4 source info event start prior
    (( run < GITHUB_RUN_ID )) || return 1
    [[ $old == "$version" ]] || release_newer "$old" "$version" || return 1
    git merge-base --is-ancestor "$target" "$sha" 2>/dev/null || return 1
    [[ $(git show "$target:$config" | release_version) == "$old" ]] || return 1
    source=$(git log --first-parent -1 --format=%H --diff-filter=A "$target" -- "changelog/$old.md") || return 1
    [[ -n $source ]] || return 1
    release_marker "$(git log -1 --format=%s "$source")" "$old" || return 1
    prior=$(git show "$source^:$config" | release_version) || return 1
    release_newer "$prior" "$old" || return 1
    git show "$target:changelog/$old.md" > "$RUNNER_TEMP/draft.md" || return 1
    jq -e --rawfile notes "$RUNNER_TEMP/draft.md" '.body==$notes' <<< "$row" >/dev/null || return 1
    info=$(release_retry release_read gh api "$repo/actions/runs/$run") || return 2
    start=$(jq -er --arg repo "$GITHUB_REPOSITORY" --arg run "$run" --arg branch "$branch" '
        select((.id|tostring)==$run and .name=="Release_Build" and .path==".github/workflows/release.yml" and
            .repository.full_name==$repo and .head_repository.full_name==$repo and .head_branch==$branch and
            (.event=="push" or .event=="workflow_dispatch") and .status=="completed" and
            (.conclusion|IN("failure","cancelled","timed_out")) and (.head_sha|test("^[0-9a-f]{40}$"))) | "\(.event) \(.head_sha)"' \
        <<< "$info") || return 1
    event=${start% *} start=${start#* }
    [[ $event == workflow_dispatch || $start == "$source" ]] || return 1
    git merge-base --is-ancestor "$source" "$start" 2>/dev/null || return 1
    git merge-base --is-ancestor "$start" "$target" || return 1
    bash .github/scripts/fltk.sh guard "$source" "$target" || return 1
}

release_stale_drafts() {
    local row id old target run tag current status failed=0
    jq -cS --arg v "$version" --argjson names "$names" '
        def bot: "github-actions[bot]";
        .[] | select(.draft==true and .prerelease==false and has("published_at") and .published_at==null and .author.login==bot and
            all(.tag_name, .target_commitish, .name, .body, .updated_at; type=="string") and (.assets|type)=="array" and
            (.tag_name|test("^draft-[1-9][0-9]*-[0-9a-f]{40}$")) and
            (.name|test("^v(0|[1-9][0-9]*)([.](0|[1-9][0-9]*)){2}$"))) |
        .name as $old | ($names|map(split($v)|join($old))) as $known |
        select(all(.assets[]; .uploader.login==bot and (.name as $n | any($known[]; .==$n))))' "$RUNNER_TEMP/releases.json" > "$RUNNER_TEMP/drafts.jsonl" || return 1
    while IFS= read -r row <&3; do
        IFS=$'\t' read -r id tag target old <<< "$(jq -r '[.id,.tag_name,.target_commitish,.name] | @tsv' <<< "$row")"
        [[ $id =~ ^[1-9][0-9]*$ && $tag =~ ^draft-([1-9][0-9]*)-([0-9a-f]{40})$ ]] || continue
        run=${BASH_REMATCH[1]}
        [[ ${BASH_REMATCH[2]} == "$target" ]] || continue
        status=0
        release_draft_stale "$row" "$old" "$target" "$run" || status=$?
        if (( status == 2 )); then echo "::warning::读不到草稿 $id 对应的运行 ${run}，已保留"; failed=1; continue; fi
        (( status == 0 )) || continue
        current=$(release_retry release_read gh api "$repo/releases/$id" | jq -cS .) ||
            { echo "::warning::回读草稿 $id 失败，已保留"; failed=1; continue; }
        [[ $current == "$row" ]] || { echo "::warning::草稿 $id 已变化，已保留"; failed=1; continue; }
        if gh api -X DELETE "$repo/releases/$id" --silent; then echo "已删除过期草稿 $id $old"
        else echo "::warning::删除草稿 $id 失败，可用 cleanup 补跑"; failed=1; fi
    done 3< "$RUNNER_TEMP/drafts.jsonl"
    (( failed == 0 )) || return 1
}

draft="draft-$GITHUB_RUN_ID-$sha"
case "$1:$OPERATION" in
    source:full)
        if git show-ref --verify --quiet "refs/tags/$version"; then echo skip=true >> "$GITHUB_OUTPUT"
        else release_source; echo "base=$base" >> "$GITHUB_OUTPUT"; fi ;;
    source:prebuild) echo "base=$sha" >> "$GITHUB_OUTPUT" ;;
    prepare:*) release_prepare ;;
    verify:full|verify:verify) release_verify ;;
    publish:full|publish:latest|cleanup:full|cleanup:cleanup)
        names=$(printf '%s\n' "${files[@]}" | jq -Rsc 'split("\n")[:-1]')
        "release_$1" ;;
    *) exit 2 ;;
esac
