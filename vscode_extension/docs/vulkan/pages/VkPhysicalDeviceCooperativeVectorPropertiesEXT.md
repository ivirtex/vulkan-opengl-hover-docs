[**VkPhysicalDeviceCooperativeVectorPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceCooperativeVectorPropertiesEXT.html) — Structure describing cooperative vector properties supported by an implementation

The `VkPhysicalDeviceCooperativeVectorPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_cooperative_vector
typedef struct VkPhysicalDeviceCooperativeVectorPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    VkShaderStageFlags cooperativeVectorSupportedStages;
    VkBool32 cooperativeVectorTrainingFloat16Accumulation;
    VkBool32 cooperativeVectorTrainingFloat32Accumulation;
    uint32_t maxCooperativeVectorComponents;
} VkPhysicalDeviceCooperativeVectorPropertiesEXT;
```

```c
// Provided by VK_NV_cooperative_vector
// Equivalent to VkPhysicalDeviceCooperativeVectorPropertiesEXT
typedef VkPhysicalDeviceCooperativeVectorPropertiesEXT VkPhysicalDeviceCooperativeVectorPropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `cooperativeVectorSupportedStages` is a bitfield of [VkShaderStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) describing the shader stages that cooperative vector instructions are supported in. `cooperativeVectorSupportedStages` will have the [VK\_SHADER\_STAGE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlagBits.html) bit set if any of the physical device’s queues support [VK\_QUEUE\_COMPUTE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html).
- `cooperativeVectorTrainingFloat16Accumulation` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the implementation supports cooperative vector training functions accumulating 16-bit floating-point results.
- `cooperativeVectorTrainingFloat32Accumulation` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the implementation supports cooperative vector training functions accumulating 32-bit floating-point results.
- `maxCooperativeVectorComponents` indicates the maximum number of components that **can** participate in a cooperative vector operation.

## Description

If the `VkPhysicalDeviceCooperativeVectorPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_cooperative_vector.html), [VK\_NV\_cooperative\_vector](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_cooperative_vector.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkShaderStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderStageFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
