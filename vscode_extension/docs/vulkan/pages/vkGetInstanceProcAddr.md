[**vkGetInstanceProcAddr**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetInstanceProcAddr.html) — Return a function pointer for a command

Function pointers for all Vulkan commands **can** be obtained by calling:

```c
// Provided by VK_VERSION_1_0
PFN_vkVoidFunction vkGetInstanceProcAddr(
    VkInstance instance,
    const char* pName);
```

## Parameters

- `instance` is the instance that the function pointer will be compatible with, or `NULL` for commands not dependent on any instance.
- `pName` is the name of the command to obtain.

## Description

`vkGetInstanceProcAddr` itself is obtained in a platform- and loader- specific manner. Typically, the loader library will export this command as a function symbol, so applications **can** link against the loader library, or load it dynamically and look up the symbol using platform-specific APIs.

The table below defines the various use cases for `vkGetInstanceProcAddr` and expected return value (“fp” is “function pointer”) for each case. A valid returned function pointer (“fp”) **must** not be `NULL`.

The returned function pointer is of type [PFN\_vkVoidFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkVoidFunction.html), and **must** be cast to the type of the command being queried before use.

| `instance` | `pName` | return value |
|---|---|---|
| \*1 | `NULL` | [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) |
| invalid non-`NULL` instance | \*1 | [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) |
| `NULL` | *global command*2 | fp |
| `NULL` | [vkGetInstanceProcAddr](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetInstanceProcAddr.html) | fp5 |
| instance | [vkGetInstanceProcAddr](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetInstanceProcAddr.html) | fp |
| instance | core *dispatchable command* | fp3 |
| instance | enabled instance extension dispatchable command for `instance` | fp3 |
| instance | available device extension4 dispatchable command for `instance` | fp3 |
| any other case, not covered above | | `NULL` |

Table 1. `vkGetInstanceProcAddr` behavior

1. "\*" means any representable value for the parameter (including valid values, invalid values, and `NULL`).
2. The global commands are: [vkEnumerateInstanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceVersion.html), [vkEnumerateInstanceExtensionProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceExtensionProperties.html), [vkEnumerateInstanceLayerProperties](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceLayerProperties.html), and [vkCreateInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html). Dispatchable commands are all other commands which are not global.
3. The returned function pointer **must** only be called with a dispatchable object (the first parameter) that is `instance` or a child of `instance`, e.g. [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html), or [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html).
4. An “available device extension” is a device extension supported by any physical device enumerated by `instance`.
5. Starting with Vulkan 1.2, `vkGetInstanceProcAddr` can resolve itself with a `NULL` instance pointer.

## See Also

[PFN\_vkVoidFunction](https://docs.vulkan.org/refpages/latest/refpages/source/PFN_vkVoidFunction.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html)
