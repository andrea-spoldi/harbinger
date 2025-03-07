#!/bin/bash

# Configuration
VERSION_FILE="helpers/version.lua"  # Path to the file containing version info

# Fallback mechanism for determining current version
get_current_version() {
    # First, try to get version from the latest release
    if [ -n "$CI_JOB_TOKEN" ] && [ -n "$CI_API_V4_URL" ] && [ -n "$CI_PROJECT_ID" ]; then
        local api_version=$(curl -s --header "JOB-TOKEN: $CI_JOB_TOKEN" \
                       "${CI_API_V4_URL}/projects/${CI_PROJECT_ID}/releases" | \
                       jq '.[0].tag_name // empty' -r)

        # Remove 'v' prefix if present
        api_version=${api_version#v}

        if [ -n "$api_version" ]; then
            # Just return the version without any echo messages
            echo "$api_version"
            return
        fi
    fi

    # If no API version, try to read from version file
    if [ -f "$VERSION_FILE" ]; then
        local file_version=$(grep -o 'version\.current = "[^"]*"' "$VERSION_FILE" | cut -d'"' -f2)
        if [ -n "$file_version" ]; then
            echo "$file_version"
            return
        fi
    fi

    # Default to 0.1.0 if no version found
    echo "0.1.0"
}

# Get current version and ensure it's properly formatted
current_version=$(get_current_version)
echo "Current version detected: $current_version"

# Parse version components and ensure they're treated as integers
IFS='.' read -r major minor patch <<< "$current_version"
# Convert to integers (with fallback to 0 if empty)
major=${major:-0}
minor=${minor:-0}
patch=${patch:-0}
major=$((major))
minor=$((minor))
patch=$((patch))

echo "Parsed version: $major.$minor.$patch"

# Store the current commit information for release notes
CURRENT_COMMIT_HASH=$(git log -1 --pretty=%h)
CURRENT_COMMIT_MSG=$(git log -1 --pretty=%s)
echo "Current commit: $CURRENT_COMMIT_MSG ($CURRENT_COMMIT_HASH)"

# Determine the type of version bump
commit_message=$(git log -1 --pretty=%B)
echo "Analyzing commit message: $commit_message"

if [[ "$commit_message" == *"BREAKING CHANGE"* ]]; then
    ((major++))
    minor=0
    patch=0
    echo "BREAKING CHANGE detected - bumping major version"
    BUMP_TYPE="Major"
elif [[ "$commit_message" =~ ^feat[[:space:]]*: ]]; then
    ((minor++))
    patch=0
    echo "Feature detected - bumping minor version"
    BUMP_TYPE="Minor"
elif [[ "$commit_message" =~ ^fix[[:space:]]*: ]]; then
    ((patch++))
    echo "Fix detected - bumping patch version"
    BUMP_TYPE="Patch"
else
    echo "No version change pattern detected in commit message"
    echo "No version changes will be made"
    exit 0
fi

# Construct the new version
new_version="$major.$minor.$patch"
echo "New version will be: $new_version"

# Check if version file exists
if [ ! -f "$VERSION_FILE" ]; then
    echo "Warning: Version file $VERSION_FILE does not exist. Creating it..."
    mkdir -p $(dirname "$VERSION_FILE")
    echo "local version = {}" > "$VERSION_FILE"
    echo "version.current = \"$new_version\"" >> "$VERSION_FILE"
    echo "return version" >> "$VERSION_FILE"
else
    # Update version file with cross-platform support
    if [[ "$OSTYPE" == "darwin"* ]]; then
        sed -i '' "s/version\.current = \"[^\"]*\"/version.current = \"$new_version\"/" "$VERSION_FILE"
    else
        sed -i "s/version\.current = \"[^\"]*\"/version.current = \"$new_version\"/" "$VERSION_FILE"
    fi
    echo "Updated version in $VERSION_FILE to $new_version"
fi

# Generate release notes
echo "Generating release notes for version $new_version"
RELEASE_NOTES_FILE="release_notes.md"

echo "# Release $new_version" > $RELEASE_NOTES_FILE
echo "" >> $RELEASE_NOTES_FILE
echo "## What's Changed" >> $RELEASE_NOTES_FILE

# Get all commits since the last tag
git fetch --tags 2>/dev/null || true
LAST_TAG=$(git describe --tags --abbrev=0 2>/dev/null || echo "")
if [ -z "$LAST_TAG" ]; then
    echo "No previous tags found. Including all commits."
    COMMIT_RANGE="HEAD"
else
    echo "Getting commits since tag $LAST_TAG"
    COMMIT_RANGE="$LAST_TAG..HEAD"
fi

# Function to append formatted commit messages to release notes
append_category() {
    local category=$1
    local pattern=$2
    local header=$3

    # Get matching commits from the commit range
    local commits=$(git log --pretty=format:"- %s (%h)" $COMMIT_RANGE | grep -E "$pattern" || true)

    # Add current commit if it matches the pattern but isn't in the list
    if [[ "$CURRENT_COMMIT_MSG" =~ $pattern ]] && ! echo "$commits" | grep -q "$CURRENT_COMMIT_HASH"; then
        local current="- $CURRENT_COMMIT_MSG ($CURRENT_COMMIT_HASH)"
        if [ -z "$commits" ]; then
            commits="$current"
        else
            commits="$current"$'\n'"$commits"
        fi
    fi

    if [ ! -z "$commits" ]; then
        echo "" >> $RELEASE_NOTES_FILE
        echo "### $header" >> $RELEASE_NOTES_FILE
        echo "$commits" >> $RELEASE_NOTES_FILE
    fi
}

# Add breaking changes
append_category "breaking" "BREAKING CHANGE" "⚠️ Breaking Changes"

# Add features
append_category "features" "^feat" "✨ New Features"

# Add fixes
append_category "fixes" "^fix" "🐛 Bug Fixes"

# Add other changes
OTHER_COMMITS=$(git log --pretty=format:"- %s (%h)" $COMMIT_RANGE | grep -v -E "^- (feat|fix|BREAKING CHANGE)" || true)
if [ ! -z "$OTHER_COMMITS" ]; then
    echo "" >> $RELEASE_NOTES_FILE
    echo "### 🔄 Other Changes" >> $RELEASE_NOTES_FILE
    echo "$OTHER_COMMITS" >> $RELEASE_NOTES_FILE
fi

# Add tag summary section
echo "" >> $RELEASE_NOTES_FILE
echo "## Release Summary" >> $RELEASE_NOTES_FILE
echo "- **Version:** $new_version" >> $RELEASE_NOTES_FILE
echo "- **Type:** $BUMP_TYPE Release" >> $RELEASE_NOTES_FILE
echo "- **Date:** $(date '+%Y-%m-%d')" >> $RELEASE_NOTES_FILE

# Commit version change - use [version-bump] marker for CI filtering
git config --global user.email "ci@example.com"
git config --global user.name "CI"
git add "$VERSION_FILE"
git commit -m "chore: bump version to $new_version [version-bump]"

# Check if tag already exists locally
if git tag -l "$new_version" | grep -q "$new_version"; then
    echo "Warning: Tag $new_version already exists locally, deleting it"
    git tag -d "$new_version"
fi

# Create tag with release notes
echo "Creating tag $new_version with release notes"
git tag -a "$new_version" -m "Release $new_version" -m "$(cat $RELEASE_NOTES_FILE)"

# Export variables for use in other jobs
echo "NEW_VERSION=$new_version" > version.env
echo "RELEASE_NOTES=$(cat $RELEASE_NOTES_FILE | base64 -w 0)" >> version.env
echo "TAG_NAME=$new_version" >> version.env

echo "Version updated successfully to $new_version"
echo "Changes are committed and tag is created - CI will handle pushing"
