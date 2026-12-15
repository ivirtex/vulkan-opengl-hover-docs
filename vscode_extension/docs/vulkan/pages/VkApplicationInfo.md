[**VkApplicationInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationInfo.html) — Structure specifying application information

The `VkApplicationInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkApplicationInfo {
    VkStructureType sType;
    const void* pNext;
    const char* pApplicationName;
    uint32_t applicationVersion;
    const char* pEngineName;
    uint32_t engineVersion;
    uint32_t apiVersion;
} VkApplicationInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `pApplicationName` is `NULL` or is a pointer to a null-terminated UTF-8 string containing the name of the application.
- `applicationVersion` is an unsigned integer variable containing the developer-supplied version number of the application.
- `pEngineName` is `NULL` or is a pointer to a null-terminated UTF-8 string containing the name of the engine (if any) used to create the application.
- `engineVersion` is an unsigned integer variable containing the developer-supplied version number of the engine used to create the application.
- `apiVersion` **must** be the highest version of Vulkan that the application is designed to use, encoded as described in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-coreversions-versionnumbers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#extendingvulkan-coreversions-versionnumbers). The patch version number specified in `apiVersion` is ignored when creating an instance object. The variant version of the instance **must** match that requested in `apiVersion`.

## Description

Vulkan 1.0 implementations were required to return [VK\_ERROR\_INCOMPATIBLE\_DRIVER](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) if `apiVersion` was larger than 1.0. Implementations that support Vulkan 1.1 or later **must** not return [VK\_ERROR\_INCOMPATIBLE\_DRIVER](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) for any value of `apiVersion` .

> Because Vulkan 1.0 implementations **may** fail with [VK\_ERROR\_INCOMPATIBLE\_DRIVER](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), applications **should** determine the version of Vulkan available before calling [vkCreateInstance](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateInstance.html). If [vkGetInstanceProcAddr](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetInstanceProcAddr.html) returns `NULL` for [vkEnumerateInstanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceVersion.html), it is a Vulkan 1.0 implementation. Otherwise, the application **can** call [vkEnumerateInstanceVersion](https://docs.vulkan.org/refpages/latest/refpages/source/vkEnumerateInstanceVersion.html) to determine the version of Vulkan.

As long as the instance supports at least Vulkan 1.1, an application **can** use different versions of Vulkan with an instance than it does with a device or physical device.

> The Khronos validation layers will treat `apiVersion` as the highest API version the application targets, and will validate API usage against the minimum of that version and the implementation version (instance or device, depending on context). If an application tries to use functionality from a greater version than this, a validation error will be triggered.
>
> For example, if the instance supports Vulkan 1.1 and three physical devices support Vulkan 1.0, Vulkan 1.1, and Vulkan 1.2, respectively, and if the application sets `apiVersion` to 1.2, the application **can** use the following versions of Vulkan:
>
> - Vulkan 1.0 **can** be used with the instance and with all physical devices.
> - Vulkan 1.1 **can** be used with the instance and with the physical devices that support Vulkan 1.1 and Vulkan 1.2.
> - Vulkan 1.2 **can** be used with the physical device that supports Vulkan 1.2.
>
> If we modify the above example so that the application sets `apiVersion` to 1.1, then the application **must** not use Vulkan 1.2 functionality on the physical device that supports Vulkan 1.2.

> Providing a `NULL` [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html)::`pApplicationInfo` or providing an `apiVersion` of 0 is equivalent to providing an `apiVersion` of `VK_MAKE_API_VERSION(0,1,0,0)`.

### Valid Usage

- If `apiVersion` is not `0`, then it **must** be greater than or equal to [VK\_API\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_API_VERSION_1_0.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkInstanceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstanceCreateInfo.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
