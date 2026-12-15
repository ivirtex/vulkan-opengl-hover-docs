[**VkSurfaceCapabilitiesPresentBarrierNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesPresentBarrierNV.html) — Structure describing present barrier capabilities of a surface

The `VkSurfaceCapabilitiesPresentBarrierNV` structure is defined as:

```c
// Provided by VK_NV_present_barrier
typedef struct VkSurfaceCapabilitiesPresentBarrierNV {
    VkStructureType sType;
    void* pNext;
    VkBool32 presentBarrierSupported;
} VkSurfaceCapabilitiesPresentBarrierNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentBarrierSupported` is a boolean describing whether the surface is able to make use of the present barrier feature.

## Description

This structure **can** be included in the `pNext` chain of [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html) to determine support for present barrier access. If `presentBarrierSupported` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), it indicates that the present barrier feature is not obtainable for this surface.

## See Also

[VK\_NV\_present\_barrier](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_present_barrier.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
