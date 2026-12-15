[**VkPhysicalDeviceGpaPropertiesAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGpaPropertiesAMD.html) — Structure describing GPU performance API properties for a physical device

The `VkPhysicalDeviceGpaPropertiesAMD` structure is defined as:

```c
// Provided by VK_AMD_gpa_interface
typedef struct VkPhysicalDeviceGpaPropertiesAMD {
    VkStructureType sType;
    void* pNext;
    VkPhysicalDeviceGpaPropertiesFlagsAMD flags;
    VkDeviceSize maxSqttSeBufferSize;
    uint32_t shaderEngineCount;
    uint32_t perfBlockCount;
    VkGpaPerfBlockPropertiesAMD* pPerfBlocks;
} VkPhysicalDeviceGpaPropertiesAMD;
```

## Members

The members of the `VkPhysicalDeviceGpaPropertiesAMD` structure describe the following:

## Description

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `maxSqttSeBufferSize` is the SQTT buffer size per engine.
- `shaderEngineCount` is the number of shader engines.
- `perfBlockCount` is the number of entries in `pPerfBlocks`.
- `pPerfBlocks` is a pointer to an array of [VkGpaPerfBlockPropertiesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockPropertiesAMD.html) structures containing the available performance blocks.

If the `VkPhysicalDeviceGpaPropertiesAMD` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

Note that, as opposed to other physical device property structures, `VkPhysicalDeviceGpaPropertiesAMD` needs [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html) to be called twice to obtain the `pPerfBlocks` array, similar to an enumeration function. If `pPerfBlocks` is `NULL`, then the number of performance blocks is returned in `perfBlockCount`. Otherwise, `perfBlockCount` **must** be set by the application to the number of elements in the `pPerfBlocks` array, and on return the variable is overwritten with the number of elements actually written to `pPerfBlocks`.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkGpaPerfBlockPropertiesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockPropertiesAMD.html), [VkPhysicalDeviceGpaPropertiesFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGpaPropertiesFlagsAMD.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
