[**VkImportMetalSharedEventInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImportMetalSharedEventInfoEXT.html) — Structure that identifies a VkSemaphore or VkEvent object and corresponding Metal Shared Event object to use.

To import a Metal `id<MTLSharedEvent>` object to underlie a [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) or [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html) object, include a `VkImportMetalSharedEventInfoEXT` structure in the `pNext` chain of the [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html) or [VkEventCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkEventCreateInfo.html) structure in a [vkCreateSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSemaphore.html) or [vkCreateEvent](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateEvent.html) command, respectively.

The `VkImportMetalSharedEventInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkImportMetalSharedEventInfoEXT {
    VkStructureType sType;
    const void* pNext;
    MTLSharedEvent_id mtlSharedEvent;
} VkImportMetalSharedEventInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `mtlSharedEvent` is the Metal `id<MTLSharedEvent>` object that is to underlie the [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) or [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html).

## Description

If the `pNext` chain of the [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html) structure includes both `VkImportMetalSharedEventInfoEXT` and [VkSemaphoreTypeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html), the `signaledValue` property of the imported `id<MTLSharedEvent>` object will be set to [VkSemaphoreTypeCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfo.html)::`initialValue`.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
