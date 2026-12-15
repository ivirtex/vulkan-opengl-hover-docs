[**VkPhysicalDeviceSubgroupProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html) — Structure describing subgroup support for an implementation

The `VkPhysicalDeviceSubgroupProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkPhysicalDeviceSubgroupProperties {
    VkStructureType sType;
    void* pNext;
    uint32_t subgroupSize;
    VkShaderStageFlags supportedStages;
    VkSubgroupFeatureFlags supportedOperations;
    VkBool32 quadOperationsInAllStages;
} VkPhysicalDeviceSubgroupProperties;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `subgroupSize` is the default number of invocations in each subgroup. `subgroupSize` is at least 1 if any of the physical device’s queues support [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html). `subgroupSize` is a power-of-two.
- `supportedStages` is a bitfield of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) describing the shader stages that [group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-group-operations) with [subgroup scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup) are supported in. `supportedStages` will have the [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) bit set if any of the physical device’s queues support [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).
- `supportedOperations` is a bitmask of [VkSubgroupFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) specifying the sets of [group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-group-operations) with [subgroup scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-scope-subgroup) supported on this device. `supportedOperations` will have the [VK\_SUBGROUP\_FEATURE\_BASIC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) bit set if any of the physical device’s queues support [VK\_QUEUE\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) or [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).
- `quadOperationsInAllStages` is a boolean specifying whether [quad group operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shaders-quad-operations) are available in all stages, or are restricted to fragment and compute stages.

If the `VkPhysicalDeviceSubgroupProperties` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

If `supportedOperations` includes [VK\_SUBGROUP\_FEATURE\_QUAD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html), or the [`shaderSubgroupUniformControlFlow`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSubgroupUniformControlFlow) feature is enabled, `subgroupSize` **must** be greater than or equal to 4.

If the [`shaderQuadControl`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderQuadControl) feature is supported, `supportedOperations` **must** include [VK\_SUBGROUP\_FEATURE\_QUAD\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html).

If [VK\_KHR\_shader\_subgroup\_rotate](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_subgroup_rotate.html) is supported, and the implementation advertises support with a [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html)::`specVersion` greater than or equal to 2, and the [`shaderSubgroupRotate`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSubgroupRotate) feature is supported, [VK\_SUBGROUP\_FEATURE\_ROTATE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) **must** be returned in [VkPhysicalDeviceVulkan11Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Properties.html)::`subgroupSupportedOperations` and [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`supportedOperations`. If [VK\_KHR\_shader\_subgroup\_rotate](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_subgroup_rotate.html) is supported, and the implementation advertises support with a [VkExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtensionProperties.html)::`specVersion` greater than or equal to 2, and the [`shaderSubgroupRotateClustered`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSubgroupRotateClustered) feature is supported, [VK\_SUBGROUP\_FEATURE\_ROTATE\_CLUSTERED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) **must** be returned in [VkPhysicalDeviceVulkan11Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Properties.html)::`subgroupSupportedOperations` and [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`supportedOperations`.

If Vulkan 1.4 is supported, [VK\_SUBGROUP\_FEATURE\_ROTATE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) and [VK\_SUBGROUP\_FEATURE\_ROTATE\_CLUSTERED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) **must** be returned in [VkPhysicalDeviceSubgroupProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSubgroupProperties.html)::`supportedOperations` and [VkPhysicalDeviceVulkan11Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Properties.html)::`subgroupSupportedOperations`.

> [VK\_SUBGROUP\_FEATURE\_ROTATE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) and [VK\_SUBGROUP\_FEATURE\_ROTATE\_CLUSTERED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html) were added in version 2 of the [VK\_KHR\_shader\_subgroup\_rotate](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_subgroup_rotate.html) extension, after the initial release, so there are implementations that do not advertise these bits. Applications should use the [`shaderSubgroupRotate`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSubgroupRotate) and [`shaderSubgroupRotateClustered`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSubgroupRotateClustered) features to determine and enable support. These bits are advertised here for consistency and for future dependencies.

If the [`shaderSubgroupPartitioned`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-shaderSubgroupPartitioned) feature is supported, `supportedOperations` **must** include [VK\_SUBGROUP\_FEATURE\_PARTITIONED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlagBits.html).

## See Also

[VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSubgroupFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubgroupFeatureFlags.html)
