[**VkPhysicalDeviceShaderSplitBarrierPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderSplitBarrierPropertiesEXT.html) — Structure describing split barrier properties supported by an implementation

The `VkPhysicalDeviceShaderSplitBarrierPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_shader_split_barrier
typedef struct VkPhysicalDeviceShaderSplitBarrierPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    uint32_t splitBarrierReservedSharedMemory;
} VkPhysicalDeviceShaderSplitBarrierPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `splitBarrierReservedSharedMemory` is the number of bytes of shared memory reserved for the implementation when the module executes `OpControlBarrierArriveEXT` or `OpControlBarrierWaitEXT` instructions.

## Description

If the `VkPhysicalDeviceShaderSplitBarrierPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_shader\_split\_barrier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_shader_split_barrier.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
