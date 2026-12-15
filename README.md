# Learning Go: A Different Perspective on Programming

## Overview

This repository documents my journey of learning Go through personal notes, practical experiments, and short exercises.

Coming from a Python background, I wanted to explore programming from a different perspective, understand how things work under the hood, and challenge myself to think differently about software development.

## Purpose

One of my main motivations for learning Go is to develop a deeper understanding of fundamental programming concepts, particularly:

- Memory management
- Garbage collection
- Concurrency and goroutines
- Pointers and memory allocation
- Compilation and executable binaries

Another motivation came from a challenge I encountered while building both personal and company projects: **Docker image sizes**.

Coming from Python, I often found myself working with Docker images approaching 1 GB. Even after optimizations, using slim or Alpine-based images, and applying other build improvements, I struggled to get some images below 800 MB.

I know there are better ways to optimize Python applications, and I'm actively exploring them. However, I became particularly interested in Go's approach to building standalone executables.

The idea that I could compile an application into a binary, without needing to install the Go runtime or carry an entire language environment into production, was fascinating.

With minimal runtime dependencies (depending on the application and whether CGO is enabled), this opens up opportunities to build significantly smaller Docker images.

What started as an attempt to understand and address a pain point I experienced with Python has turned into an opportunity to explore broader software engineering concepts and discover optimization techniques that can be applied across different languages and projects.

## Learn Along With Me

If you're also learning Go, or simply curious about the concepts I'm exploring, feel free to check out this repository and clone it.

I'd appreciate your feedback, corrections, and suggestions, especially where I may have misunderstood a concept, overlooked something important, or explained something incorrectly.

This is a learning journey, not a definitive guide. I'm documenting what I learn along the way, and I'm always open to different perspectives.

**Let's learn, experiment, and get better together!**
