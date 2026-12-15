[**VK_DEFINE_HANDLE**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_HANDLE.html) — Declare a dispatchable object handle

`VK_DEFINE_HANDLE` defines a [dispatchable handle](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-objectmodel-overview) type.

```c
// Provided by VK_VERSION_1_0
#define VK_DEFINE_HANDLE(object) typedef struct object##_T* object;
```

## Description

- `object` is the name of the resulting C type.

The only dispatchable handle types are those related to device and instance management, such as [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html)
