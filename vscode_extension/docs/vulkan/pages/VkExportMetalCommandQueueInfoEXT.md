[**VkExportMetalCommandQueueInfoEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExportMetalCommandQueueInfoEXT.html) — Structure that identifies a VkQueue object and corresponding Metal MTLCommandQueue object

To export the Metal `MTLCommandQueue` object underlying a [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object, include a `VkExportMetalCommandQueueInfoEXT` structure in the `pNext` chain of the `pMetalObjectsInfo` parameter of a [vkExportMetalObjectsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkExportMetalObjectsEXT.html) call.

The `VkExportMetalCommandQueueInfoEXT` structure is defined as:

```c
// Provided by VK_EXT_metal_objects
typedef struct VkExportMetalCommandQueueInfoEXT {
    VkStructureType sType;
    const void* pNext;
    VkQueue queue;
    MTLCommandQueue_id mtlCommandQueue;
} VkExportMetalCommandQueueInfoEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `queue` is a [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html).
- `mtlCommandQueue` is the Metal `id<MTLCommandQueue>` object underlying the [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object in `queue`. The implementation will return the `MTLCommandQueue` in this member, or it will return `NULL` if no `MTLCommandQueue` could be found underlying the [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) object.

## See Also

[VK\_EXT\_metal\_objects](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_metal_objects.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
