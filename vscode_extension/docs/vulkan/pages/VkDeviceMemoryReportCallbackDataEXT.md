[**VkDeviceMemoryReportCallbackDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportCallbackDataEXT.html) — Structure specifying parameters returned to the callback

The definition of `VkDeviceMemoryReportCallbackDataEXT` is:

```c
// Provided by VK_EXT_device_memory_report
typedef struct VkDeviceMemoryReportCallbackDataEXT {
    VkStructureType sType;
    void* pNext;
    VkDeviceMemoryReportFlagsEXT flags;
    VkDeviceMemoryReportEventTypeEXT type;
    uint64_t memoryObjectId;
    VkDeviceSize size;
    VkObjectType objectType;
    uint64_t objectHandle;
    uint32_t heapIndex;
} VkDeviceMemoryReportCallbackDataEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is 0 and reserved for future use.
- `type` is a [VkDeviceMemoryReportEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) type specifying the type of event reported in this `VkDeviceMemoryReportCallbackDataEXT` structure.
- `memoryObjectId` is the unique id for the underlying memory object as described below.
- `size` is the size of the memory object in bytes. If `type` is [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_IMPORT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) or [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATION\_FAILED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), `size` is a valid [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html) value. Otherwise, `size` is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).
- `objectType` is a [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) value specifying the type of the object associated with this device memory report event. If `type` is [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_FREE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_IMPORT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_UNIMPORT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) or [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATION\_FAILED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), `objectType` is a valid [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) enum. Otherwise, `objectType` is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).
- `objectHandle` is the object this device memory report event is attributed to. If `type` is [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_FREE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_IMPORT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) or [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_UNIMPORT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), `objectHandle` is a valid Vulkan handle of the type associated with `objectType` as defined in the [`VkObjectType` and Vulkan Handle Relationship](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#debugging-object-types) table. Otherwise, `objectHandle` is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).
- `heapIndex` describes which memory heap this device memory allocation is made from. If `type` is [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) or [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATION\_FAILED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), `heapIndex` corresponds to one of the valid heaps from the [VkPhysicalDeviceMemoryProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMemoryProperties.html) structure. Otherwise, `heapIndex` is [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

## Description

`memoryObjectId` is used to avoid double-counting on the same memory object.

If an internally-allocated device memory object or a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) **cannot** be exported, `memoryObjectId` **must** be unique in the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

If an internally-allocated device memory object or a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) supports being exported via [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html), `memoryObjectId` **must** be unique system wide.

If an internal device memory object or a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) is backed by an external memory object imported via [VK\_EXTERNAL\_MEMORY\_HANDLE\_TYPE\_ANDROID\_HARDWARE\_BUFFER\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryHandleTypeFlagBitsKHR.html), `memoryObjectId` **must** be unique system wide.

### Implementor’s Note

If the heap backing an internally-allocated device memory **cannot** be used to back [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), implementations **can** advertise that heap with no types.

> This structure should only be considered valid during the lifetime of the triggered callback.
>
> For [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_ALLOCATE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) and [VK\_DEVICE\_MEMORY\_REPORT\_EVENT\_TYPE\_IMPORT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html) events, `objectHandle` usually will not yet exist when the application or tool receives the callback. `objectHandle` will only exist when the create or allocate call that triggered the event returns, and if the allocation or import ends up failing `objectHandle` will not ever exist.

## See Also

[PFN\_vkDeviceMemoryReportCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkDeviceMemoryReportCallbackEXT.html), [VK\_EXT\_device\_memory\_report](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_device_memory_report.html), [VkDeviceMemoryReportEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportEventTypeEXT.html), [VkDeviceMemoryReportFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportFlagsEXT.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
