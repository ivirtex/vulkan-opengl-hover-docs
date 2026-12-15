[**PFN_vkDebugUtilsMessengerCallbackEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkDebugUtilsMessengerCallbackEXT.html) — Application-defined debug messenger callback function

The prototype for the [VkDebugUtilsMessengerCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCreateInfoEXT.html)::`pfnUserCallback` function implemented by the application is:

```c
// Provided by VK_EXT_debug_utils
typedef VkBool32 (*PFN_vkDebugUtilsMessengerCallbackEXT)(
    VkDebugUtilsMessageSeverityFlagBitsEXT messageSeverity,
    VkDebugUtilsMessageTypeFlagsEXT messageTypes,
    const VkDebugUtilsMessengerCallbackDataEXT* pCallbackData,
    void* pUserData);
```

## Parameters

- `messageSeverity` specifies the [VkDebugUtilsMessageSeverityFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageSeverityFlagBitsEXT.html) that triggered this callback.
- `messageTypes` is a bitmask of [VkDebugUtilsMessageTypeFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagBitsEXT.html) specifying which type of event(s) triggered this callback.
- `pCallbackData` contains all the callback related data in the [VkDebugUtilsMessengerCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCallbackDataEXT.html) structure.
- `pUserData` is the application-defined user data pointer, equal to the value of [VkDebugUtilsMessengerCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCreateInfoEXT.html)::`pUserData` specified when the [VkDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerEXT.html) object was created.

## Description

The callback returns a [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), which is interpreted in a layer-specified manner. The application **should** always return [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html). The [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) value is reserved for use in layer development.

### Valid Usage

- The callback **must** not make calls to any Vulkan commands

## See Also

[VK\_EXT\_debug\_utils](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_utils.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkDebugUtilsMessageSeverityFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageSeverityFlagBitsEXT.html), [VkDebugUtilsMessageTypeFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessageTypeFlagsEXT.html), [VkDebugUtilsMessengerCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCallbackDataEXT.html), [VkDebugUtilsMessengerCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerCreateInfoEXT.html)
