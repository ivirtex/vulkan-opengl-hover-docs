[**SubgroupEqMask**](https://docs.vulkan.org/refpages/latest/refpages/source/SubgroupEqMask.html) — Mask of shader invocations in a subgroup with the same subgroup local invocation ID

## Description

`SubgroupEqMask`

Decorating a variable with the `SubgroupEqMask` builtin decoration will make that variable contain the *subgroup mask* of the current subgroup invocation. The bit corresponding to the `SubgroupLocalInvocationId` is set in the variable decorated with `SubgroupEqMask`. All other bits are set to zero.

`SubgroupEqMaskKHR` is an alias of `SubgroupEqMask`.

### Valid Usage

- The variable decorated with `SubgroupEqMask` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `SubgroupEqMask` **must** be declared as a four-component vector of 32-bit integer values
