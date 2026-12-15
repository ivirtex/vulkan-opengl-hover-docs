[**vkDestroyDebugUtilsMessengerEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDebugUtilsMessengerEXT.html) — Destroy a debug messenger object

To destroy a `VkDebugUtilsMessengerEXT` object, call:

```c
// Provided by VK_EXT_debug_utils
void vkDestroyDebugUtilsMessengerEXT(
    VkInstance instance,
    VkDebugUtilsMessengerEXT messenger,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `instance` is the instance where the callback was created.
- `messenger` is the [VkDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerEXT.html) object to destroy. `messenger` is an externally synchronized object and **must** not be used on more than one thread at a time. This means that `vkDestroyDebugUtilsMessengerEXT` **must** not be called when a callback is active.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- If `VkAllocationCallbacks` were provided when `messenger` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `messenger` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `messenger` **must** be externally synchronized

The application **must** ensure that [vkDestroyDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyDebugUtilsMessengerEXT.html) is not executed in parallel with any Vulkan command that is also called with `instance` or child of `instance` as the dispatchable argument.

## See Also

[VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerEXT.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html)
