[**VkDisplayModeCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeCreateInfoKHR.html) — Structure specifying parameters of a newly created display mode object

The `VkDisplayModeCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_display
typedef struct VkDisplayModeCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkDisplayModeCreateFlagsKHR flags;
    VkDisplayModeParametersKHR parameters;
} VkDisplayModeCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use, and **must** be zero.
- `parameters` is a [VkDisplayModeParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeParametersKHR.html) structure describing the display parameters to use in creating the new mode. If the parameters are not compatible with the specified display, the implementation **must** return [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html).

## See Also

[VK\_KHR\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_display.html), [VkDisplayModeCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeCreateFlagsKHR.html), [VkDisplayModeParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeParametersKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateDisplayModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDisplayModeKHR.html)
