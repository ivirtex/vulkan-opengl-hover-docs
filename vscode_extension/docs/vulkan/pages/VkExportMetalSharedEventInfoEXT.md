[**VkExportMetalSharedEventInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalSharedEventInfoEXT.html) — Structure that identifies a VkSemaphore or VkEvent object and corresponding Metal MTLSharedEvent object

To export the Metal `MTLSharedEvent` object underlying a [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) or [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html) object, include a `VkExportMetalSharedEventInfoEXT` structure in the `pNext` chain of the `pMetalObjectsInfo` parameter of a [vkExportMetalObjectsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkExportMetalObjectsEXT.html) call.

The `VkExportMetalSharedEventInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkExportMetalSharedEventInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkSemaphore semaphore;
    VkEvent event;
    MTLSharedEvent_id mtlSharedEvent;
} VkExportMetalSharedEventInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `semaphore` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or a [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html).
- `event` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html) or a [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html).
- `mtlSharedEvent` is the Metal `id<MTLSharedEvent>` object underlying the [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) or [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html) object in `semaphore` or `event`, respectively. The implementation will return the `MTLSharedEvent` in this member, or it will return `NULL` if no `MTLSharedEvent` could be found underlying the [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) or [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html) object.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
