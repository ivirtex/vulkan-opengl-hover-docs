[**vkGetQueueInternalHandleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueInternalHandleNV.html) — Get an internal handle for a queue

To obtain an internal handle for a queue, call:

```c
// Provided by VK_NV_internal_handle
void vkGetQueueInternalHandleNV(
    VkQueue queue,
    VkInternalHandleNV* pHandle);
```

## Parameters

- `queue` is the queue to query.
- `pHandle` is a pointer to a [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html) value in which the internal handle is returned.

## See Also

[VK\_NV\_internal\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_internal_handle.html), [VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
