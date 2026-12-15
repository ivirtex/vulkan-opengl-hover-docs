[**VkDeviceDeviceMemoryReportCreateInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDeviceMemoryReportCreateInfoEXT.html) — Register device memory report callbacks for a Vulkan device

To register callbacks for underlying device memory events of type [VkDeviceMemoryReportEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), add one or multiple [VkDeviceDeviceMemoryReportCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDeviceMemoryReportCreateInfoEXT.html) structures to the `pNext` chain of the [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) structure.

```c
// Provided by VK_EXT_device_memory_report
typedef struct VkDeviceDeviceMemoryReportCreateInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkDeviceMemoryReportFlagsEXT flags;
    PFN_vkDeviceMemoryReportCallbackEXT pfnUserCallback;
    void* pUserData;
} VkDeviceDeviceMemoryReportCreateInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is 0 and reserved for future use.
- `pfnUserCallback` is the application callback function to call.
- `pUserData` is `NULL` or an application-defined user data pointer to be passed to the callback.

## Description

The callback **may** be called from multiple threads simultaneously.

The callback **must** be called only once by the implementation when a [VkDeviceMemoryReportEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) event occurs.

> The callback could be called from a background thread other than the thread calling the Vulkan commands.

## See Also

[PFN\_vkDeviceMemoryReportCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkDeviceMemoryReportCallbackEXT.html), [VK\_EXT\_device\_memory\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_memory_report.html), [VkDeviceMemoryReportFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportFlagsEXT.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
