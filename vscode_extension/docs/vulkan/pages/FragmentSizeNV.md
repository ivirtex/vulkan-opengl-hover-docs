[**FragmentSizeNV**](https://docs.vulkan.org/refpages/latest/refpages/source/FragmentSizeNV.html) — Size of the screen-space area covered by the fragment

## Description

`FragmentSizeNV`

Decorating a variable with the `FragmentSizeNV` built-in decoration will make that variable contain the width and height of the fragment.

### Valid Usage

- The `FragmentSizeNV` decoration **must** be used only within the `Fragment` `Execution` `Model`
- The variable decorated with `FragmentSizeNV` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `FragmentSizeNV` **must** be declared as a two-component vector of 32-bit integer values
