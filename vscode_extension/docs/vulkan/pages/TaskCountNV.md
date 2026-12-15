[**TaskCountNV**](https://docs.vulkan.org/refpages/latest/refpages/source/TaskCountNV.html) — Number of mesh shader workgroups that will be generated

## Description

`TaskCountNV`

Decorating a variable with the `TaskCountNV` decoration will make that variable contain the task count. The task count specifies the number of subsequent mesh shader workgroups that get generated upon completion of the task shader.

### Valid Usage

- The `TaskCountNV` decoration **must** be used only within the `TaskNV` `Execution` `Model`
- The variable decorated with `TaskCountNV` **must** be declared using the `Output` `Storage` `Class`
- The variable decorated with `TaskCountNV` **must** be declared as a scalar 32-bit integer value
