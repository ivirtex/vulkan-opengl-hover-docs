[**SubgroupLeMask**](https://docs.vulkan.org/refpages/latest/refpages/source/SubgroupLeMask.html) — Mask of shader invocations in a subgroup with the same or lower subgroup local invocation ID

## Description

`SubgroupLeMask`

Decorating a variable with the `SubgroupLeMask` builtin decoration will make that variable contain the *subgroup mask* of the current subgroup invocation. The bits corresponding to the invocations less than or equal to `SubgroupLocalInvocationId` are set in the variable decorated with `SubgroupLeMask`. All other bits are set to zero.

`SubgroupLeMaskKHR` is an alias of `SubgroupLeMask`.

### Valid Usage

- The variable decorated with `SubgroupLeMask` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `SubgroupLeMask` **must** be declared as a four-component vector of 32-bit integer values
