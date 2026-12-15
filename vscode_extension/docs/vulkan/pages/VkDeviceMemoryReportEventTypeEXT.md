[**VkDeviceMemoryReportEventTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) — Events that can occur on a device memory object

Possible values of [VkDeviceMemoryReportCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportCallbackDataEXT.html)::`type`, specifying event types which cause the device driver to call the callback, are:

```c
// Provided by VK_EXT_device_memory_report
typedef enum VkDeviceMemoryReportEventTypeEXT {
    VK_DEVICE_MEMORY_REPORT_EVENT_TYPE_ALLOCATE_EXT = 0,
    VK_DEVICE_MEMORY_REPORT_EVENT_TYPE_FREE_EXT = 1,
    VK_DEVICE_MEMORY_REPORT_EVENT_TYPE_IMPORT_EXT = 2,
    VK_DEVICE_MEMORY_REPORT_EVENT_TYPE_UNIMPORT_EXT = 3,
    VK_DEVICE_MEMORY_REPORT_EVENT_TYPE_ALLOCATION_FAILED_EXT = 4,
} VkDeviceMemoryReportEventTypeEXT;
```

## Description

- [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) specifies this event corresponds to the allocation of an internal device memory object or a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html).
- [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_FREE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) specifies this event corresponds to the deallocation of an internally-allocated device memory object or a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html).
- [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_IMPORT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) specifies this event corresponds to the import of an external memory object.
- [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_UNIMPORT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) specifies this event is the release of an imported external memory object.
- [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATION\_FAILED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) specifies this event corresponds to the failed allocation of an internal device memory object or a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html).

## See Also

[VK\_EXT\_device\_memory\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_memory_report.html), [VkDeviceMemoryReportCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportCallbackDataEXT.html)
