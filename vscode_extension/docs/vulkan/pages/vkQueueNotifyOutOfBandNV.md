[**vkQueueNotifyOutOfBandNV**](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueNotifyOutOfBandNV.html) — Notify out of band queue

To mark a queue as *out of band*, so that all `vkQueueSubmit` calls on the queue are ignored for latency evaluation, call:

```c
// Provided by VK_NV_low_latency2
void vkQueueNotifyOutOfBandNV(
    VkQueue queue,
    const VkOutOfBandQueueTypeInfoNV* pQueueTypeInfo);
```

## Parameters

- `queue` is the VkQueue to be marked as out of band.
- `pQueueTypeInfo` is a pointer to a [VkOutOfBandQueueTypeInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeInfoNV.html) structure specifying the queue type.

### Command Properties

- **Command Buffer Levels** -
- **Render Pass Scope** -
- **Video Coding Scope** -
- **Supported Queue Types** Any
- **Command Type** -

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkOutOfBandQueueTypeInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOutOfBandQueueTypeInfoNV.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
