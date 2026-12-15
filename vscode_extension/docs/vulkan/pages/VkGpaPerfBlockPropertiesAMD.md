[**VkGpaPerfBlockPropertiesAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockPropertiesAMD.html) — Structure describing GPU performance API block properties for a physical device

The `VkGpaPerfBlockPropertiesAMD` structure is defined as:

```c
// Provided by VK_AMD_gpa_interface
typedef struct VkGpaPerfBlockPropertiesAMD {
    VkGpaPerfBlockAMD blockType;
    VkGpaPerfBlockPropertiesFlagsAMD flags;
    uint32_t instanceCount;
    uint32_t maxEventID;
    uint32_t maxGlobalOnlyCounters;
    uint32_t maxGlobalSharedCounters;
    uint32_t maxStreamingCounters;
} VkGpaPerfBlockPropertiesAMD;
```

## Members

The members of the `VkGpaPerfBlockPropertiesAMD` structure describe the following:

## Description

- `blockType` is a [VkGpaPerfBlockAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockAMD.html) specifying the performance block type.
- `flags` is reserved for future use.
- `instanceCount` is the number of instances of this block that are available in the device.
- `maxEventID` is the maximum event ID for this block.
- `maxGlobalOnlyCounters` is the number of counters available only for global counters.
- `maxGlobalSharedCounters` is the total counters available including state shared between global and streaming performance monitor counters.
- `maxStreamingCounters` is the maximum number of counters available for streaming only.

If the `VkGpaPerfBlockPropertiesAMD` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkGpaPerfBlockAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockAMD.html), [VkGpaPerfBlockPropertiesFlagsAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockPropertiesFlagsAMD.html), [VkPhysicalDeviceGpaPropertiesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGpaPropertiesAMD.html)
