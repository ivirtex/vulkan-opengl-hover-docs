[**VkDisplayPlaneInfo2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPlaneInfo2KHR.html) — Structure defining the intended configuration of a display plane

The `VkDisplayPlaneInfo2KHR` structure is defined as:

```c
// Provided by VK_KHR_get_display_properties2
typedef struct VkDisplayPlaneInfo2KHR {
    VkStructureType sType;
    const void* pNext;
    VkDisplayModeKHR mode;
    uint32_t planeIndex;
} VkDisplayPlaneInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `mode` is the display mode the application intends to program when using the specified plane.

## Description

> This parameter also implicitly specifies a display.

- `planeIndex` is the plane which the application intends to use with the display.

The members of `VkDisplayPlaneInfo2KHR` correspond to the arguments to [vkGetDisplayPlaneCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayPlaneCapabilitiesKHR.html), with `sType` and `pNext` added for extensibility.

### Host Synchronization

- Host access to `mode` **must** be externally synchronized

## See Also

[VK\_KHR\_get\_display\_properties2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_display_properties2.html), [VkDisplayModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetDisplayPlaneCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDisplayPlaneCapabilities2KHR.html)
