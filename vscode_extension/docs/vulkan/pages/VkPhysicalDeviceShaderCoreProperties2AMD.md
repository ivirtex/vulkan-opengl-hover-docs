[**VkPhysicalDeviceShaderCoreProperties2AMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderCoreProperties2AMD.html) — Structure describing shader core properties that can be supported by an implementation

The `VkPhysicalDeviceShaderCoreProperties2AMD` structure is defined as:

```c
// Provided by VK_AMD_shader_core_properties2
typedef struct VkPhysicalDeviceShaderCoreProperties2AMD {
    VkStructureType sType;
    void* pNext;
    VkShaderCorePropertiesFlagsAMD shaderCoreFeatures;
    uint32_t activeComputeUnitCount;
} VkPhysicalDeviceShaderCoreProperties2AMD;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `shaderCoreFeatures` is a bitmask of [VkShaderCorePropertiesFlagBitsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCorePropertiesFlagBitsAMD.html) indicating the set of features supported by the shader core.
- `activeComputeUnitCount` is an unsigned integer value indicating the number of compute units that have been enabled.

## Description

If the `VkPhysicalDeviceShaderCoreProperties2AMD` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_AMD\_shader\_core\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_shader_core_properties2.html), [VkShaderCorePropertiesFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderCorePropertiesFlagsAMD.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
