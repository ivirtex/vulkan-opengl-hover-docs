[**SubgroupSize**](https://docs.vulkan.org/refpages/latest/refpages/source/SubgroupSize.html) — Size of a subgroup

## Description

`SubgroupSize`

Decorating a variable with the `SubgroupSize` builtin decoration will make that variable contain the implementation-dependent [number of invocations in a subgroup](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-subgroupSize). This value **must** be a power-of-two integer.

If the shader was created with [varying subgroup size allowed](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-varying-subgroup-size), the `SubgroupSize` decorated variable will contain the subgroup size for each subgroup that gets dispatched. This value **must** be between [`minSubgroupSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-minSubgroupSize) and [`maxSubgroupSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-maxSubgroupSize) and **must** be uniform with [subgroup scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup).

If the shader was created with a [required subgroup size](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-required-subgroup-size), the `SubgroupSize` decorated variable will match that value.

If the shader does not allow [varying subgroup sizes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-varying-subgroup-size), the variable decorated with `SubgroupSize` will match [`subgroupSize`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-subgroupSize).

The maximum number of invocations that an implementation can support per subgroup is 128.

### Valid Usage

- The variable decorated with `SubgroupSize` **must** be declared using the `Input` `Storage` `Class`
- The variable decorated with `SubgroupSize` **must** be declared as a scalar 32-bit integer value
