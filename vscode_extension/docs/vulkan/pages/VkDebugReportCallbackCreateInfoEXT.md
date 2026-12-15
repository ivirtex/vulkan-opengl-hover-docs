[**VkDebugReportCallbackCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackCreateInfoEXT.html) — Structure specifying parameters of a newly created debug report callback

The definition of [VkDebugReportCallbackCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackCreateInfoEXT.html) is:

```c
// Provided by VK_EXT_debug_report
typedef struct VkDebugReportCallbackCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDebugReportFlagsEXT flags;
    PFN_vkDebugReportCallbackEXT pfnCallback;
    void* pUserData;
} VkDebugReportCallbackCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkDebugReportFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) specifying which event(s) will cause this callback to be called.
- `pfnCallback` is the application callback function to call.
- `pUserData` is `NULL` or an application-defined user data pointer to be passed to the callback.

## Description

For each `VkDebugReportCallbackEXT` that is created the `VkDebugReportCallbackCreateInfoEXT`::`flags` determine when that `VkDebugReportCallbackCreateInfoEXT`::`pfnCallback` is called. When an event happens, the implementation will do a bitwise AND of the event’s [VkDebugReportFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagBitsEXT.html) flags to each `VkDebugReportCallbackEXT` object’s flags. For each non-zero result the corresponding callback will be called. The callback will come directly from the component that detected the event, unless some other layer intercepts the calls for its own purposes (filter them in a different way, log to a system error log, etc.).

An application **may** receive multiple callbacks if multiple `VkDebugReportCallbackEXT` objects were created. A callback will always be executed in the same thread as the originating Vulkan call.

A callback may be called from multiple threads simultaneously (if the application is making Vulkan calls from multiple threads).

## See Also

[PFN\_vkDebugReportCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkDebugReportCallbackEXT.html), [VK\_EXT\_debug\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_report.html), [VkDebugReportFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateDebugReportCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDebugReportCallbackEXT.html)
