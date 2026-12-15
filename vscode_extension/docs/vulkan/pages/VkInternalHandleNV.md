[**VkInternalHandleNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html) — Opaque internal driver handle type

[VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html) represents an opaque internal driver handle for a Vulkan object, as returned by [vkGetPhysicalDeviceInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceInternalHandleNV.html), [vkGetDeviceInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceInternalHandleNV.html), [vkGetQueueInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueInternalHandleNV.html), or [vkGetCommandBufferInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCommandBufferInternalHandleNV.html):

```c
// Provided by VK_NV_internal_handle
typedef struct VkInternalObjectNV* VkInternalHandleNV;
```

## Description

[VkInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkInternalHandleNV.html) is defined as a pointer to an incomplete `VkInternalObjectNV` structure. The contents and layout of the memory referenced by these handles are implementation-defined. Applications **must** not interpret or dereference these handles. This extension defines no Vulkan interface that consumes them. An application **must** only pass them to external APIs that accept them. The operations performed by those external APIs are outside the scope of this Specification.

The internal handle returned for a valid object is never `NULL`.

Each returned internal handle remains valid for the lifetime of its corresponding Vulkan object:

- Internal handles for a `VkPhysicalDevice` remain valid until the `VkInstance` used to enumerate that physical device is destroyed.
- Internal handles for a `VkDevice` remain valid until that device is destroyed.
- Internal handles for a `VkQueue` remain valid until the `VkDevice` that owns the queue is destroyed.
- Internal handles for a `VkCommandBuffer` remain valid until that command buffer is freed. This includes freeing the command buffer explicitly with [vkFreeCommandBuffers](https://docs.vulkan.org/refpages/latest/refpages/source/vkFreeCommandBuffers.html) and freeing it implicitly when its command pool is destroyed.

All synchronization requirements that apply to the original Vulkan handles also apply when accessing objects through the corresponding internal handles. Specifically, the application **must** externally synchronize access to an object between the Vulkan API and any external API using its internal handle.

## See Also

[VK\_NV\_internal\_handle](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_internal_handle.html), [vkGetCommandBufferInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetCommandBufferInternalHandleNV.html), [vkGetDeviceInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceInternalHandleNV.html), [vkGetPhysicalDeviceInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceInternalHandleNV.html), [vkGetQueueInternalHandleNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueInternalHandleNV.html)
