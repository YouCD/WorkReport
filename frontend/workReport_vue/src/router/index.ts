import { createRouter, createWebHashHistory } from 'vue-router'
import Layout from '@/components/LayoutBase/Layout.vue'
import Login from '@/components/login/Login.vue'

const router = createRouter({
    history: createWebHashHistory(),
    routes: [
        {
            path: '/login',
            name: 'login',
            component: Login,
            meta: { needLogin: false },
        },

        {
            path: '/',
            name: 'workLog',
            component: Layout,
            meta: { needLogin: true, title: 'workLog' },
            children: [
                {
                    path: '/home',
                    name: 'home',
                    component: () => import(/* webpackChunkName: "home" */ "@/components/home/home.vue"),
                    meta: { needLogin: true, title: 'home' }
                },
                {
                    path: '/workLogList',
                    name: 'workLogList',
                    component: () => import(/* webpackChunkName: "seal" */ "@/components/workLog/workLogList.vue"),
                    meta: { needLogin: true, title: 'workLogList' }
                },

            ]
        },
        {
            path: '/',
            name: 'sys',
            component: Layout,
            meta: { needLogin: true, title: 'sys' },
            children: [
                {
                    path: '/sys/sysDic',
                    name: 'sysDic',
                    component: () => import(/* webpackChunkName: "seal" */ "@/components/sys/sysDic.vue"),
                    meta: { needLogin: true, title: 'sysDic' }
                },
            ]
        },

        // 未知路由兜底：统一回到首页（守卫会接着检查登录状态）
        {
            path: '/:pathMatch(.*)*',
            redirect: '/home',
        },
    ],
});

// 只允许站内合法相对路径作为跳转目标：防止 redirect 参数嵌套（/login 套 /login）以及开放重定向
function isValidRedirect(redirect: string): boolean {
    return !!redirect && redirect.startsWith('/') && !redirect.startsWith('//') && !redirect.startsWith('/login')
}

router.beforeEach((to, from, next) => {
    const isAuthenticated = !!localStorage.getItem('jwt')

    // 根路径统一跳首页
    if (to.path === '/') {
        next({ path: '/home', replace: true })
        return
    }

    // 已登录访问登录页：回到 redirect 目标（非法则回首页），避免停留在登录页
    if (to.path === '/login') {
        if (isAuthenticated) {
            const redirect = typeof to.query.redirect === 'string' ? to.query.redirect : ''
            next({ path: isValidRedirect(redirect) ? redirect : '/home', replace: true })
        } else {
            next()
        }
        return
    }

    // 需要登录但未登录：跳登录页，并把目标路由作为参数，登录成功后跳回
    if (to.meta.needLogin && !isAuthenticated) {
        next({
            path: '/login',
            query: { redirect: to.fullPath },
            replace: true,
        })
        return
    }

    // 这个一定要加，没有next()页面不会跳转的。这部分还不清楚的去翻一下官网就明白了
    next()
});
export default router
//
// router.beforeEach((to, from, next) => {
//   const cookieData = getCookie("SignInstate"); // cookie赋值给变量, 判断登录否true/false
//   if (to.name === "login") {
//     if (cookieData === "true") {  // true 表示登录
//       // 普通判断是否登录
//       const TOKEN = JSON.parse(localStorage.dcaw_token);  // 获取本地存储的登录信息
//
//       if (TOKEN.role === "admin" || TOKEN.role === "teacher") {  // TOKEN.role 表示登录用户类别
//         next({
//           path: "/Teacher/experimentManage"
//         });
//       } else if (TOKEN.role === "student") {
//         next({
//           path: "/Student/practice"
//         });
//       }
//     } else {
//       next();
//     }
//   }
// };
