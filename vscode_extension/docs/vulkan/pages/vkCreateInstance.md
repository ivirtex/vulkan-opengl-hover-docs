[**vkCreateInstance**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html) — Create a new Vulkan instance

To create an instance object, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkCreateInstance(
    const VkInstanceCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkInstance* pInstance);
```

## Parameters

- `pCreateInfo` is a pointer to a [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html) structure controlling creation of the instance.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pInstance` is a pointer to a [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html) handle in which the resulting instance is returned.

## Description

`vkCreateInstance` verifies that the requested layers exist. If not, `vkCreateInstance` will return [VK\_ERROR\_LAYER\_NOT\_PRESENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). Next `vkCreateInstance` verifies that the requested extensions are supported (e.g. in the implementation or in any enabled instance layer) and if any requested extension is not supported, `vkCreateInstance` **must** return [VK\_ERROR\_EXTENSION\_NOT\_PRESENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html). After verifying and enabling the instance layers and extensions the `VkInstance` object is created and returned to the application. If a requested extension is only supported by a layer, both the layer and the extension need to be specified at `vkCreateInstance` time for the creation to succeed.

### Valid Usage

- All [required extensions](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-extensions-extensiondependencies) for each extension in the [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html)::`ppEnabledExtensionNames` list **must** also be present in that list

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_EXTENSION_NOT_PRESENT`, `VK_ERROR_INCOMPATIBLE_DRIVER`, `VK_ERROR_INITIALIZATION_FAILED`, `VK_ERROR_LAYER_NOT_PRESENT`, `VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html), [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html)
