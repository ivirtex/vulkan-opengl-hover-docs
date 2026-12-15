[**PFN_vkDeviceMemoryReportCallbackEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkDeviceMemoryReportCallbackEXT.html) — Application-defined device memory report callback function

The prototype for the [VkDeviceDeviceMemoryReportCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDeviceMemoryReportCreateInfoEXT.html)::`pfnUserCallback` function implemented by the application is:

```c
// Provided by VK_EXT_device_memory_report
typedef void (*PFN_vkDeviceMemoryReportCallbackEXT)(
    const VkDeviceMemoryReportCallbackDataEXT* pCallbackData,
    void* pUserData);
```

## Parameters

- `pCallbackData` contains all the callback related data in the [VkDeviceMemoryReportCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportCallbackDataEXT.html) structure.
- `pUserData` is the application-defined user data pointer, equal to the value of [VkDeviceDeviceMemoryReportCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDeviceMemoryReportCreateInfoEXT.html)::`pUserData` specified when the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) object was created.

## Description

The callback **must** not make calls to any Vulkan commands.

## See Also

[VK\_EXT\_device\_memory\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_memory_report.html), [VkDeviceDeviceMemoryReportCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDeviceMemoryReportCreateInfoEXT.html), [VkDeviceMemoryReportCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportCallbackDataEXT.html)
